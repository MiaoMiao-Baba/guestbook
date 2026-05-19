#!/bin/sh
# 文件留言簿 - 安装脚本（飞牛 NAS 上以 root 或 sudo 执行一次）

set -e

DIR="$(cd "$(dirname "$0")" && pwd)"
BIN="$DIR/guestbook"

chmod +x "$BIN"

cat > /etc/systemd/system/guestbook.service << EOF
[Unit]
Description=文件留言簿
After=network.target

[Service]
Type=simple
WorkingDirectory=$DIR
ExecStart=$BIN
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
systemctl enable guestbook
systemctl start guestbook

echo ""
echo "文件留言簿已安装并启动！"
echo "访问 http://$(hostname -I | awk '{print $1}'):8080"
echo ""
echo "管理命令："
echo "  systemctl status guestbook   # 查看状态"
echo "  systemctl restart guestbook  # 重启（改完前端文件后执行）"
echo "  systemctl stop guestbook     # 停止"
