#!/bin/sh
# 文件留言板 - 安装脚本（飞牛 NAS 上以 root 或 sudo 执行一次）

set -e

DIR="$(cd "$(dirname "$0")" && pwd)"
BIN="$DIR/fileshare"

chmod +x "$BIN"

cat > /etc/systemd/system/fileshare.service << EOF
[Unit]
Description=文件留言板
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
systemctl enable fileshare
systemctl start fileshare

echo ""
echo "文件留言板已安装并启动！"
echo "访问 http://$(hostname -I | awk '{print $1}'):8080"
echo ""
echo "管理命令："
echo "  systemctl status fileshare   # 查看状态"
echo "  systemctl restart fileshare  # 重启（改完前端文件后执行）"
echo "  systemctl stop fileshare     # 停止"
