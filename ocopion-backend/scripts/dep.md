# Linux 专用账号部署

适用于已在 `/opt/apps/ocopion-backend` 运行的 Linux amd64 服务。迁移会短暂停服，先暂停自动发布，保留管理员会话。下文假设现有管理连接为 `root@qyhever`，请按实际 SSH 别名替换。

| 账号 | 权限 |
| --- | --- |
| root | 一次性迁移，管理 systemd unit、sudoers 和 SSH 授权 |
| ocopion-deploy | SSH 发布，拥有程序和配置，只能通过 sudo 重启指定服务 |
| ocopion | 禁止登录，无 sudo 权限，只读程序和配置，可写日志、运行数据、业务文件和私有临时目录 |

两个账号共用主组 `ocopion`。程序权限为 `0750`，配置为 `0640`。服务仍能读取数据库等生产凭据，应用被入侵后应轮换这些凭据并排查业务数据。

## 1. 核对生产环境

在 Linux 服务器以 root 执行。确认 Nginx worker 的组、实际配置路径和已有 unit 覆盖项。示例使用 Debian 或 Ubuntu，其他发行版请确认有 Bash、systemd、sudo、rsync、useradd 和 runuser。

```bash
systemctl cat ocopion.service
ps -eo user,group,args | grep '[n]ginx: worker'
cd /opt/apps/ocopion-backend
grep -E '^[[:space:]]*(filename|[a-z_]*path|port):' app.yml prod.yml
ls -ld /opt /opt/apps . public public/meta.json /usr/share/nginx/html
du -sh . /usr/share/nginx/html/ocopion-*
```

- 脚本要求两个新账号尚不存在，应用目录无软链接，父目录允许新账号穿越。现有 unit 应位于 `/etc/systemd/system/ocopion.service`。先检查有无覆盖运行身份、执行额外特权命令的 drop-in。
- 默认端口为 8301。日志在 `./log`。脚本会递归改变 `/usr/share/nginx/html/ocopion-{uploads,larges,chunks,txt-videos,videos}` 的属主和组，请确认都是后端专用目录。路径不同时，同步调整脚本和 unit 的 `ReadWritePaths`。备份这些目录或做磁盘快照。
- unit 通过环境变量将测速和 Clash 输出移到 `./runtime/`。迁移保留旧文件并复制现有结果。依赖旧路径的外部任务需改用新路径。模板仍从 `./data/clash-template.yaml` 读取。
- 如果发现已入侵的迹象，请先隔离主机，从可信环境恢复。以下步骤用于正常迁移。

## 2. 准备独立 SSH 密钥

在本地后端目录执行。私钥留在本机，服务器只接收公钥。不要复用可登录 root 的密钥。

```bash
ssh-keygen -t ed25519 -f ~/.ssh/ocopion_deploy -C ocopion-local
ssh root@qyhever 'install -d -m 0700 /root/ocopion-migration'
scp scripts/ocopion.service scripts/migrate-service.sh ~/.ssh/ocopion_deploy.pub root@qyhever:/root/ocopion-migration/
```

## 3. 备份并迁移

在服务器以 root 执行。把 `www-data` 换成第 1 步查到的组名，例如 `nginx`。脚本校验 unit 和 sudoers 后创建用户、停止旧服务、安装新 unit、迁移权限并启动。任一步出错先排查，切勿重复创建账号或恢复 root 运行。

```bash
(
  set -eu
  cd /root/ocopion-migration
  umask 077
  tar -C / -czf before.tar.gz etc/systemd/system/ocopion.service opt/apps/ocopion-backend
  bash migrate-service.sh www-data
  install -d -o ocopion-deploy -g ocopion -m 0700 /home/ocopion-deploy/.ssh
  install -o ocopion-deploy -g ocopion -m 0600 ocopion_deploy.pub /home/ocopion-deploy/.ssh/authorized_keys
)
```

## 4. 在服务器验收

预期进程身份为 `ocopion:ocopion`，`NoNewPrivs` 为 1，`CapEff` 为全零，HTTP 请求返回部署时间。再实际测试上传、下载和视频生成。

```bash
cd /opt/apps/ocopion-backend
systemctl is-active ocopion.service
pid=$(systemctl show -p MainPID --value ocopion.service)
ps -o user,group,pid,args -p "$pid"
grep -E '^(NoNewPrivs|CapEff):' "/proc/$pid/status"
sudo -l -U ocopion-deploy
runuser -u ocopion -- sh -ec '
  test -r prod.yml
  for f in . ocopion app.yml prod.yml /etc/systemd/system/ocopion.service; do
    if test -w "$f"; then echo "异常可写 $f"; exit 1; fi
  done
  test -w log && test -w runtime
'
curl -fsS http://127.0.0.1:8301/public/meta.json
journalctl -u ocopion.service -n 50 --no-pager
```

启用测速时，检查 `runuser -u ocopion -- test -x /opt/cfst/cfst_linux_amd64/cfst`，并确认同目录的 `ip.txt` 和 Clash 模板可读。业务目录使用 setgid 继承 Nginx 组。附件由 Go 以 `0600` 创建，直接通过 Nginx 读取可能返回 403，应通过后端下载接口访问。不要向 Nginx 授予读取生产配置的权限。

## 5. 日常发布

在本机 `~/.ssh/config` 的通配规则前添加独立别名。将 `HostName` 和端口替换为实际值。

```sshconfig
Host ocopion-prod
    HostName example.com
    Port 22
    User ocopion-deploy
    IdentityFile ~/.ssh/ocopion_deploy
    IdentitiesOnly yes
```

在本地后端目录执行。第二条命令会覆盖服务器的 `prod.yml`，先核对本地生产配置。

```bash
ssh ocopion-prod 'id && sudo -n -l'
DEPLOY_TARGET=ocopion-prod bash scripts/deploy.sh
```

GitHub Actions 继续使用 `SERVER_HOST` 和 `SERVER_PORT`。为 CI 单独运行 `ssh-keygen -t ed25519 -N '' -f ~/.ssh/ocopion_ci`，再运行 `ssh-copy-id -i ~/.ssh/ocopion_ci.pub ocopion-prod`。设置仓库 Secrets 中的 `BACKEND_SERVER_USER` 为 `ocopion-deploy`，`BACKEND_SERVER_SSH_RSA` 为该 CI 私钥全文。CI 保留服务器的 `prod.yml`。前端仍使用原 Secrets，撤销旧密钥前先核对其余使用方。

## 排障和回退

若服务启动失败，检查 `journalctl -u ocopion.service -n 100` 和 `log/ocopion.log`。遇到 `226/NAMESPACE` 先检查所有可写目录是否存在。修改 unit 后执行 `systemctl daemon-reload` 和 `systemctl restart ocopion.service`。

如需退回原程序，在服务器以 root 执行以下命令，保留非特权 unit 和新权限。先确认备份可信。不要将旧 root unit 指向发布账号可替换的程序。

```bash
(
  set -eu
  cd /root/ocopion-migration
  app=opt/apps/ocopion-backend
  systemctl stop ocopion.service
  runuser -u ocopion-deploy -- tar -xzf - -C "/$app" --strip-components=3 \
    "$app/ocopion" "$app/app.yml" "$app/prod.yml" < before.tar.gz
  runuser -u ocopion-deploy -- chmod 0750 "/$app/ocopion"
  runuser -u ocopion-deploy -- chmod 0640 "/$app/app.yml" "/$app/prod.yml"
  systemctl start ocopion.service
)
```

权限配置参考 [systemd.exec](https://man7.org/linux/man-pages/man5/systemd.exec.5.html) 和 [sudoers](https://man7.org/linux/man-pages/man5/sudoers.5.html)。
