# 🌐 CloudFastDDNS

全平台 Go 单二进制 Cloudflare 优选 IP 自动 DDNS 工具：内置 **Web 控制台（默认端口 `9909`）**、**Cron 定时调度**、**Cloudflare（单 IP / 多 IP）DDNS**、**系统 Hosts 同步**、**多渠道消息推送**；首次运行根据当前系统与架构独立按需拉取 `cfst`（[XIU2/CloudflareSpeedTest](https://github.com/XIU2/CloudflareSpeedTest)）。

无需安装 Python、Go、Bash 或 `jq`，原生支持 **Windows**、**Linux**、**Armbian**、**OpenWrt** 与 **Docker**。

---

## ✨ 功能特性

- **零依赖单二进制**：前后端（含 `web/static/index.html`）打包为一个可执行文件，开箱即用。
- **独立拉取 `cfst`**：首次初始化按系统/架构自动从 GitHub Releases 下载并持久化 `cfst` / `cfst.exe`（支持 `PROXY` 加速与失败回退直连），后续启动或测速不再重复下载。
- **Web 控制台 (`9909`)**：可视化编辑 `config.conf`、手动启动/停止测速、实时清洗后的测速进度日志、优选 IP 结果榜与一键复制。
- **可靠 DDNS 更新**：自动逐级解析 Cloudflare `Zone ID`（带重试与完整错误提示），确认有有效优选 IP 后再更新记录。
- **全平台 Hosts 与定时**：内置 5 段 Cron 调度器；安全原地更新系统 Hosts 托管区块（兼容 Linux `/etc/hosts`、Docker 挂载文件及 Windows `hosts`）。
- **多渠道推送**：支持 Telegram、PushPlus、Server 酱、PushDeer、企业微信、Synology Chat。

---

## 📦 从 Releases 下载使用

前往本仓库 **[Releases](../../releases)** 下载对应系统与架构的压缩包：

| 平台 | 下载文件 | 运行方式 |
| :--- | :--- | :--- |
| **Windows (x86_64)** | `cloudfastddns_windows_amd64.zip` | 解压后双击 `start.bat` 或运行 `cloudfastddns.exe` |
| **Windows (ARM64)** | `cloudfastddns_windows_arm64.zip` | 解压后双击 `start.bat` 或运行 `cloudfastddns.exe` |
| **Linux / Armbian (x86_64)** | `cloudfastddns_linux_amd64.tar.gz` | 解压后运行 `./cloudfastddns` 或 `sudo ./install-systemd.sh` |
| **Linux / Armbian (ARM64 / N1 / 树莓派)** | `cloudfastddns_linux_arm64.tar.gz` | 解压后运行 `./cloudfastddns` 或 `sudo ./install-systemd.sh` |
| **Linux / Armbian (ARMv7 32位)** | `cloudfastddns_linux_armv7.tar.gz` | 解压后运行 `./cloudfastddns` 或 `sudo ./install-systemd.sh` |
| **OpenWrt (x86_64 / ARM64 / ARMv7)** | `cloudfastddns_linux_*.tar.gz` | 解压后执行 `sh openwrt/install-openwrt.sh` |
| **OpenWrt (MIPS LE / MIPS / MIPS64)** | `cloudfastddns_openwrt_*.tar.gz` | 解压后执行 `sh openwrt/install-openwrt.sh` |

启动后浏览器打开 `http://127.0.0.1:9909`（或 `http://<设备IP>:9909`）。

> 若开启「同步更新到 Hosts」，Windows 需以管理员身份运行，Linux / OpenWrt 需具备写 `/etc/hosts` 权限。

---

## 🐳 Docker 部署

镜像由多阶段 Go 编译构建，基于轻量 `alpine:3.19`（支持 `linux/amd64`、`linux/arm64`、`linux/arm/v7`）：

```bash
docker run -d \
  --name cloudfastddns \
  --restart unless-stopped \
  -p 9909:9909 \
  -v /opt/cloudfastddns:/opt/cloudfastddns \
  -e TZ=Asia/Shanghai \
  -e PORT=9909 \
  -e DATA_DIR=/opt/cloudfastddns \
  xbajiu/cfstddns:latest
```

或使用 Docker Compose 从源码构建：

```bash
git clone https://github.com/xbajiu/CloudFastDDNS.git
cd CloudFastDDNS
docker compose up -d --build
```

---

## ⚙️ 命令行参数与环境变量

```text
cloudfastddns [选项]
  -port int        Web 控制台监听端口 (默认读取 PORT 环境变量，或 9909)
  -host string     监听地址 (默认读取 HOST 环境变量，或 0.0.0.0)
  -data-dir string 数据与配置目录 (默认读取 DATA_DIR 环境变量，或程序所在目录)
  -run-once        执行一次测速与 DDNS 更新后直接退出
  -init-only       仅初始化配置文件并下载 cfst 后退出
  -version         显示版本与架构信息
```

数据目录（Docker 默认 `/opt/cloudfastddns`，Releases 二进制默认为所在目录）包含：

| 路径 | 说明 |
| :--- | :--- |
| `config.conf` | 主配置文件（Web 控制台与手动修改通用） |
| `run.log` | 运行日志 |
| `.ran_before` | `cfst` 初始化完成标记 |
| `cf_ddns/cfst` (`cfst.exe`) | 自动下载的测速核心程序 |
| `cf_ddns/result.csv` | 最新一次测速完整结果 |
| `cf_ddns/ip.txt` / `ipv6.txt` | IPv4 / IPv6 优选 IP 段，支持自定义编辑 |
