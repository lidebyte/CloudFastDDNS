#!/bin/sh
set -eu

SCRIPT_DIR="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
BIN_SRC="${SCRIPT_DIR}/../cloudfastddns"
if [ ! -f "${BIN_SRC}" ]; then
    BIN_SRC="${SCRIPT_DIR}/cloudfastddns"
fi

if [ ! -f "${BIN_SRC}" ]; then
    echo "[Error] 未找到 cloudfastddns 可执行文件"
    exit 1
fi

cp -f "${BIN_SRC}" /usr/bin/cloudfastddns
chmod +x /usr/bin/cloudfastddns

mkdir -p /etc/cloudfastddns
cp -f "${SCRIPT_DIR}/cloudfastddns.init" /etc/init.d/cloudfastddns
chmod +x /etc/init.d/cloudfastddns

/etc/init.d/cloudfastddns enable
/etc/init.d/cloudfastddns restart

echo "CloudFastDDNS 已安装到 OpenWrt 并开启自启"
echo "配置与数据目录: /etc/cloudfastddns"
echo "控制台地址: http://<路由器IP>:9909"
