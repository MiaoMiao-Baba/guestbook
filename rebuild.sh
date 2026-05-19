#!/bin/sh
set -e
cd "$(dirname "$0")"

sudo docker compose down
sudo docker compose build --no-cache
sudo docker compose up -d

echo ""
echo "重建完成，访问 http://$(hostname -I | awk '{print $1}'):8080"
