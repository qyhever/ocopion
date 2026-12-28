#!/bin/bash
# 在 Linux 上由 root 执行一次，迁移已有部署。先阅读 dep.md。
set -euo pipefail
cd "$(dirname "$0")"
app=/opt/apps/ocopion-backend
unit=/etc/systemd/system/ocopion.service
web_group=${1:?请指定 Nginx worker 组，例如 www-data}
web_dirs=(/usr/share/nginx/html/ocopion-{uploads,larges,chunks,txt-videos,videos})

[[ $EUID == 0 && -x /usr/bin/systemctl && -f ocopion.service ]]
getent group "$web_group" >/dev/null
for cmd in visudo runuser systemd-analyze rsync; do command -v "$cmd" >/dev/null; done
for user in ocopion ocopion-deploy; do
    if id "$user" &>/dev/null; then
        echo "账号 $user 已存在，请检查迁移状态，避免复用其他账号" >&2
        exit 1
    fi
done
for file in ocopion app.yml prod.yml; do
    [[ -f "$app/$file" ]] || { echo "缺少 $app/$file"; exit 1; }
done
for path in "$app" "${web_dirs[@]}"; do
    [[ "$(realpath -m "$path")" == "$path" ]] || { echo "请先核对软链接 $path"; exit 1; }
done
if find "$app" -type l -print -quit | grep -q .; then
    echo "应用目录有软链接，请核对实际路径后再迁移"
    exit 1
fi
systemd-analyze verify ./ocopion.service
rule=$(mktemp)
trap 'rm -f "$rule"' EXIT
echo 'ocopion-deploy ALL=(root) NOPASSWD: /usr/bin/systemctl restart ocopion.service' > "$rule"
visudo -cf "$rule"

useradd --system --user-group --no-create-home --home-dir /nonexistent --shell "$(command -v nologin)" ocopion
useradd --create-home --home-dir /home/ocopion-deploy --gid ocopion --shell /bin/bash ocopion-deploy
chmod 0700 /home/ocopion-deploy
systemctl stop ocopion.service
install -o root -g root -m 0644 ocopion.service "$unit"
systemctl daemon-reload
[[ "$(systemctl show -p User --value ocopion.service)" == ocopion ]]
[[ "$(systemctl show -p Group --value ocopion.service)" == ocopion ]]

# 发布账号可替换程序，运行账号仅可读。
chown ocopion-deploy:ocopion "$app" "$app"/{ocopion,app.yml,prod.yml}
chmod 0750 "$app" "$app/ocopion"
chmod 0640 "$app"/{app,prod}.yml
for dir in public docs; do
    if [[ -d "$app/$dir" ]]; then
        chown -R ocopion-deploy:ocopion "$app/$dir"
        chmod -R u+rwX,g+rX,go-w "$app/$dir"
    fi
done
if [[ -d "$app/data" ]]; then
    chown -R root:ocopion "$app/data"
    chmod -R u=rwX,g=rX,o= "$app/data"
fi
install -d -m 0750 "$app/log" "$app/runtime"
for file in fast-ip.txt data/clash-kdd.yaml; do
    if [[ -f "$app/$file" ]]; then cp -n "$app/$file" "$app/runtime/"; fi
done
chown -R ocopion:ocopion "$app/log" "$app/runtime"
chmod -R u+rwX,go-rwx "$app/log" "$app/runtime"
for dir in "${web_dirs[@]}"; do
    mkdir -p "$dir"
    chown -hR "ocopion:$web_group" "$dir"
    chmod 2750 "$dir"
done

runuser -u ocopion -- test -x "$app/ocopion"
for file in app.yml prod.yml public/meta.json; do
    runuser -u ocopion -- test -r "$app/$file"
done
for dir in "$app/log" "$app/runtime" "${web_dirs[@]}"; do
    runuser -u ocopion -- test -w "$dir"
done
install -o root -g root -m 0440 "$rule" /etc/sudoers.d/ocopion-deploy
visudo -c
systemctl enable --now ocopion.service
systemctl --no-pager status ocopion.service
