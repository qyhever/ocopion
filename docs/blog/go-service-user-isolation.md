# 第一次部署 Go 服务，SSH、systemd 和 MySQL 分别该用谁的账号？

假设你在一台 Linux 服务器上部署了一个笔记 API。发布时用 SSH 上传二进制文件，服务启动后连接 MySQL，定时把统计结果写到磁盘。一天，统计任务报了 `permission denied`。你会把整个程序目录交给运行服务的用户吗？

先看它到底要写什么。很多 Go 程序会先用 `os.CreateTemp` 在目标目录里创建临时文件，再用 `os.Rename` 替换旧结果。即使结果文件可写，目录只读也会失败。可一旦放开整个程序目录的写权限，进程就有机会把自己的可执行文件也换掉。

解决这个问题的好时机是第一次部署。我们从一台新服务器开始，给发布、运行和数据库操作各自安排身份，把统计文件放到专门的目录，最后亲手验证哪些操作应该失败。

## 先画清楚谁能改什么

示例使用 Ubuntu 24.04、systemd、OpenSSH 和本机 MySQL 8。服务器架构为 amd64，已有一个能用 sudo 的管理员账号。服务名叫 `notes`，仅监听 `127.0.0.1:8301`。本地使用 Bash、Go、OpenSSH 和 rsync。下文将 `admin@example.com` 换成自己的管理连接，SSH 默认使用 22 端口。

| 身份 | 负责的操作 | 权限止于哪里 |
| --- | --- | --- |
| Linux 管理员 | 建账号、安装 unit、维护配置和 sudo 规则 | 日常发布无需管理员私钥 |
| Linux 用户 `notes-deploy` | 通过 SSH 上传程序，重启指定服务 | 不能直接读取数据库密码、修改 unit 或管理其他服务 |
| Linux 用户 `notes` | 由 systemd 启动，读取配置，写运行数据 | 无登录 Shell、无 sudo，不能替换程序 |
| MySQL 用户 `notes_schema@localhost` | 在受控会话中建表、加列和索引 | 仅用于变更表结构，凭据不交给 API |
| MySQL 用户 `notes_app@localhost` | 读取、创建和编辑笔记 | 仅限一张表，无删表、改表权限 |

Linux 检查进程的用户和组，MySQL 检查连接匹配的账号及其授权。即使服务运行在 `notes` 用户下，只要连接池用的是 MySQL 管理员密码，每个请求仍可能动用数据库管理员权限。

还有一条容易忽略的边界。**能替换程序并重启服务的人，实际上能以服务身份执行代码。** 发布账号虽然不能直接读取配置，却能上传一个读取配置的程序。因此，生产发布密钥和获准发布的代码都需要保护。若上传方不可信，应让它只能写暂存区，由独立的发布流程验证受信任构建方的签名后再安装。

## 1. 给程序、配置和数据各留一个目录

以下命令由服务器管理员执行。先安装工具，再创建两个 Linux 用户。运行账号没有家目录，发布账号有自己的主组和家目录，方便 SSH 和 rsync 工作。

```bash
sudo apt-get update
sudo apt-get install -y mysql-server rsync curl
sudo systemctl enable --now mysql

sudo useradd --system --user-group --no-create-home \
  --home-dir /nonexistent --shell /usr/sbin/nologin notes
sudo useradd --create-home --user-group --shell /bin/bash notes-deploy

sudo install -d -o notes-deploy -g notes -m 2750 /opt/notes
sudo install -d -o root -g notes -m 0750 /etc/notes
sudo install -d -o notes -g notes -m 0750 /var/lib/notes
id notes
id notes-deploy
```

`/opt/notes` 的属主可以发布，属组可以读取和进入。权限 `2750` 开头的 `2` 设置目录的 setgid 位，让新建文件继承目录的 `notes` 组。发布时还要给程序设置组执行位。**不要把发布账号加入运行组**，否则它也能通过组权限读取 `/etc/notes`。

配置由管理员维护，运行数据由服务自己管理。统计任务可以在 `/var/lib/notes` 里创建临时文件再重命名。日志直接写标准输出和标准错误，交给 journal 收集。若将来增加附件目录，再按实际用途单独授权。

## 2. 让 SSH 密钥只承担发布工作

在本地为这个服务生成专用密钥，按提示设置口令。通过已经核验过主机指纹的管理员连接传输公钥。

```bash
mkdir -p ~/.ssh
chmod 700 ~/.ssh
ssh-keygen -t ed25519 -f ~/.ssh/notes_deploy -C notes-production
scp ~/.ssh/notes_deploy.pub admin@example.com:notes_deploy.pub
```

管理员在服务器上安装公钥。使用 `restrict` 关闭端口转发、代理转发、X11 转发和伪终端等功能。它仍允许远程执行命令，rsync 就依赖这个能力。具体限制见 [OpenSSH 公钥选项](https://man.openbsd.org/sshd.8#AUTHORIZED_KEYS_FILE_FORMAT)。

```bash
sudo install -d -o notes-deploy -g notes-deploy -m 0700 /home/notes-deploy/.ssh
printf 'restrict %s\n' "$(cat ~/notes_deploy.pub)" | \
  sudo install -o notes-deploy -g notes-deploy -m 0600 /dev/stdin \
  /home/notes-deploy/.ssh/authorized_keys
```

这一步会写入新账号的首把密钥。以后给 CI 增加密钥时，每把公钥单独追加一行，方便独立撤销。CI 只保存自己的发布私钥和已核验的主机公钥记录，启用严格的主机校验。不要把首次联网扫描得到的公钥直接当作可信记录。

在本地 `~/.ssh/config` 的通配规则前加入别名，替换实际主机名。

```sshconfig
Host notes-prod
    HostName example.com
    User notes-deploy
    IdentityFile ~/.ssh/notes_deploy
    IdentitiesOnly yes
    StrictHostKeyChecking yes
```

在本地执行 `ssh notes-prod id`，输出应显示 `notes-deploy`，附加组中不应有 `sudo` 或 `notes`。如果主机校验失败，先通过服务器控制台核对主机指纹。

## 3. 建表和处理请求用两套 MySQL 凭据

在服务器上运行 `sudo mysql` 进入数据库管理会话。这里使用 Unix socket，两个账号都只匹配本机。让 MySQL 生成随机密码，把返回的两份密码分别保存在密码管理器里。

```sql
CREATE DATABASE notes CHARACTER SET utf8mb4;
CREATE USER 'notes_schema'@'localhost' IDENTIFIED BY RANDOM PASSWORD;
CREATE USER 'notes_app'@'localhost' IDENTIFIED BY RANDOM PASSWORD;
GRANT CREATE, ALTER, INDEX, INSERT ON notes.* TO 'notes_schema'@'localhost';
SELECT @@socket;
EXIT;
```

记下 socket 路径。下文假设它是 `/var/run/mysqld/mysqld.sock`。结构账号包含 `INSERT`，因为 MySQL 的部分表结构变更还需要数据操作权限。它能影响生产数据，使用时要像保护发布密钥一样保护它。详见 [MySQL 权限说明](https://dev.mysql.com/doc/refman/8.4/en/privileges-provided.html)。

用 `mysql --protocol=SOCKET -u notes_schema -p notes` 登录，按提示输入结构账号密码，执行第一份建表脚本。

```sql
CREATE TABLE entries (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    body TEXT NOT NULL
);
EXIT;
```

再用 `sudo mysql` 授予 API 业务所需的表级权限。假设产品允许创建、编辑和查看笔记，暂时没有删除功能。

```sql
GRANT SELECT, INSERT, UPDATE ON notes.entries TO 'notes_app'@'localhost';
SHOW GRANTS FOR 'notes_app'@'localhost';
EXIT;
```

以后新增表时，单独评估 API 需要哪些权限。若框架默认启动时自动建表，生产环境应把这一步移到独立的结构变更任务。授权范围可查阅 [MySQL GRANT 文档](https://dev.mysql.com/doc/refman/8.4/en/grant.html)。

管理员用 Bash 把 **应用账号** 的密码写到服务器。隐藏输入可以避免密码出现在命令历史里。配置文件只存密码本身，不加引号。

```bash
sudo -v
read -rsp 'notes_app password: ' db_password
echo
printf '%s' "$db_password" | sudo install -o root -g notes -m 0640 \
  /dev/stdin /etc/notes/db-password
unset db_password
```

## 4. 编译并上传第一个 Go 程序

先用一个很小的接口打通整条链路。它查询笔记表，空表返回 `0`。这样一次 HTTP 请求就能同时验证进程、配置文件、数据库连接和表级读取权限。

在本地新建项目，使用 Go 1.22 或更高版本。

```bash
mkdir notes && cd notes
go mod init example.com/notes
go get github.com/go-sql-driver/mysql@v1.9.3
```

将以下代码保存为 `main.go`。如果前面查出的 socket 路径不同，修改 `cfg.Addr`。

```go
package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/go-sql-driver/mysql"
)

func main() {
	password, err := os.ReadFile("/etc/notes/db-password")
	if err != nil {
		log.Fatal(err)
	}
	cfg := mysql.NewConfig()
	cfg.User, cfg.Passwd = "notes_app", string(password)
	cfg.Net, cfg.Addr = "unix", "/var/run/mysqld/mysqld.sock"
	cfg.DBName = "notes"
	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	http.HandleFunc("GET /count", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		var count int64
		if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM entries").Scan(&count); err != nil {
			log.Printf("count entries: %v", err)
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		fmt.Fprintln(w, count)
	})
	server := &http.Server{Addr: "127.0.0.1:8301", ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(server.ListenAndServe())
}
```

在本地项目目录构建并上传。ARM64 服务器改用 `GOARCH=arm64`。这里明确指定权限，避免把构建机上的属主和属组带到服务器。

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o notes-api . &&
rsync -tp --chmod=750 ./notes-api notes-prod:/opt/notes/notes-api &&
ssh notes-prod 'stat -c "%U %G %a %n" /opt/notes/notes-api'
```

预期看到 `notes-deploy notes 750 /opt/notes/notes-api`。rsync 默认先写临时文件再替换目标文件，保留这个行为，避免用 `--inplace` 覆盖正在执行的程序。

## 5. 让 systemd 固定运行身份

管理员在服务器创建系统级服务。这个 unit 由 root 管理，里面的 `User=` 和 `Group=` 决定 Go 进程的身份。发布账号不能修改这份文件，也不能改它的覆盖配置。

```bash
sudo tee /etc/systemd/system/notes.service >/dev/null <<'UNIT'
[Unit]
Description=Notes API
After=mysql.service
Wants=mysql.service

[Service]
User=notes
Group=notes
WorkingDirectory=/var/lib/notes
ExecStart=/opt/notes/notes-api
Restart=on-failure
RestartSec=3
UMask=0027
NoNewPrivileges=yes
CapabilityBoundingSet=
PrivateTmp=yes
ProtectHome=yes
ProtectSystem=strict
ReadWritePaths=/var/lib/notes
StandardOutput=journal
StandardError=journal

[Install]
WantedBy=multi-user.target
UNIT

sudo systemd-analyze verify /etc/systemd/system/notes.service &&
sudo systemctl daemon-reload &&
sudo systemctl enable --now notes.service
```

`ProtectSystem=strict` 让服务看到的常规文件系统默认只读，`ReadWritePaths` 放开业务数据目录，`PrivateTmp` 提供私有临时空间。**可写路径仍要通过 Linux 文件权限检查**。若上传失败，既要检查目录属主，也要检查 unit。详见 [systemd.exec 文件系统隔离说明](https://man7.org/linux/man-pages/man5/systemd.exec.5.html)。

接下来用 `sudo visudo -f /etc/sudoers.d/notes-deploy` 写入一条包含完整参数的规则。

```sudoers
notes-deploy ALL=(root) NOPASSWD: /usr/bin/systemctl restart notes.service
```

执行 `sudo visudo -c` 检查语法，再执行 `sudo -l -U notes-deploy` 查看所有生效的授权。预期只允许重启这个服务。不要放开 `systemctl *`，也不要让 sudo 执行发布用户能修改的脚本。

## 6. 验收时，刻意做几件应该失败的事

先由管理员确认实际进程身份和接口结果。服务处于 `active` 只能说明进程在运行，数据库密码写错时接口仍会返回 503。

```bash
pid=$(systemctl show -p MainPID --value notes.service)
ps -o user,group,pid,args -p "$pid"
sudo grep -E '^(NoNewPrivs|CapEff):' "/proc/$pid/status"
curl -fsS http://127.0.0.1:8301/count
sudo journalctl -u notes.service -n 20 --no-pager
```

预期进程属于 `notes:notes`，`NoNewPrivs` 为 1，`CapEff` 全零，空表返回 0。再用下面的脚本检查文件权限，任何一项越权都会让脚本报错。

```bash
sudo -u notes sh -ec '
  test -x /opt/notes/notes-api
  test -r /etc/notes/db-password
  test -w /var/lib/notes
  for path in /opt/notes /opt/notes/notes-api /etc/notes /etc/notes/db-password /etc/systemd/system/notes.service; do
    if test -w "$path"; then echo "意外可写 $path"; exit 1; fi
  done
' &&
sudo -u notes-deploy sh -ec '
  test -w /opt/notes
  test ! -r /etc/notes/db-password
  test ! -w /etc/systemd/system/notes.service
' && echo '文件权限检查通过'
```

这里的 `sudo -u` 只验证 Linux 身份对应的权限。要检查 systemd 给真实进程设置的挂载权限，可以在服务器执行以下命令，分别查找 `ro` 和 `rw`。

```bash
sudo nsenter -t "$pid" -m findmnt -T /opt/notes -o TARGET,OPTIONS
sudo nsenter -t "$pid" -m findmnt -T /var/lib/notes -o TARGET,OPTIONS
```

最后用 `mysql --protocol=SOCKET -u notes_app -p notes` 登录。先确认实际匹配的账号，再尝试创建一张测试表。

```sql
SELECT CURRENT_USER();
SHOW GRANTS;
SELECT COUNT(*) FROM entries;
CREATE TABLE permission_probe (id INT);
```

前三条应成功，最后一条应返回 `CREATE command denied`。如果建表成功，先检查额外授权或角色，再由管理员清理测试表。不要拿删除业务表来测试权限。

## 7. 第二次发布还需要管理员吗？

只更新二进制文件时，在本地项目目录执行下面的命令即可。把同一段命令放入 CI 时，先准备 SSH 别名和密钥，并让同一环境的发布任务串行执行。

```bash
(
  set -eu
  CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o notes-api .
  rsync -tp --chmod=750 ./notes-api notes-prod:/opt/notes/notes-api
  ssh notes-prod 'set -eu
    sudo -n /usr/bin/systemctl restart notes.service
    curl -fsS --retry 5 --retry-connrefused --retry-delay 1 --max-time 3 http://127.0.0.1:8301/count
    systemctl is-active --quiet notes.service'
)
```

`sudo -n` 会在需要密码时立即失败，避免流水线挂起。这个单机示例重启时会短暂中断，检查失败也不会自动回滚。保留上一版可信构建产物，必要时重新上传并重启。涉及表结构变更时，先确认旧版本仍能使用新表结构。

回到开头那个统计任务。现在它可以在 `/var/lib/notes` 里完成临时文件写入和替换，程序目录依然只允许发布账号写入。下次再遇到权限错误，先确认失败的是哪个身份、对哪个路径或哪张表、执行了什么操作。通常只需要调整其中一处授权。
