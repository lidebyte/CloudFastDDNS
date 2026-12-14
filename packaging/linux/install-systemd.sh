#!/bin/sh
set -eu

INSTALL_DIR="${INSTALL_DIR:-/opt/cloudfastddns}"
PORT="${PORT:-9909}"
SCRIPT_DIR="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
BIN_SRC="${SCRIPT_DIR}/cloudfastddns"

if [ ! -f "${BIN_SRC}" ]; then
    echo "[Error] 未找到 cloudfastddns 可执行文件: ${BIN_SRC}"
    exit 1
fi

if [ "$(id -u)" -ne 0 ]; then
    echo "[Error] 请使用 root 权限 (sudo) 运行安装脚本"
    exit 1
fi

mkdir -p "${INSTALL_DIR}"
cp -f "${BIN_SRC}" "${INSTALL_DIR}/cloudfastddns"
chmod +x "${INSTALL_DIR}/cloudfastddns"

cat > /etc/systemd/system/cloudfastddns.service <<EOF
[Unit]
Description=CloudFastDDNS Service
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
ExecStart=${INSTALL_DIR}/cloudfastddns -data-dir ${INSTALL_DIR} -port ${PORT}
WorkingDirectory=${INSTALL_DIR}
Restart=always
RestartSec=5
LimitNOFILE=65535

[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
systemctl enable --now cloudfastddns.service

echo "CloudFastDDNS 已安装并启动为 systemd 服务"
echo "安装目录: ${INSTALL_DIR}"
echo "控制台地址: http://<服务器IP>:${PORT}"
echo "查看日志: journalctl -u cloudfastddns -f"
