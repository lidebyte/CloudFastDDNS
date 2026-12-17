<h1>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/logo-dark.svg">
    <source media="(prefers-color-scheme: light)" srcset="assets/logo-light.svg">
    <img alt="CloudFastDDNS" src="assets/logo-light.svg" height="30" align="absmiddle">
  </picture>
  &nbsp;CloudFastDDNS
</h1>

纯 Go 单二进制 Cloudflare 优选 IP 自动 DDNS 工具：内置 **Web 控制台（`9909`）**、Cron 定时调度、Cloudflare 单/多 IP DDNS、系统 Hosts 同步与多渠道推送；首次运行按设备系统与架构自动独立拉取 `cfst`（[XIU2/CloudflareSpeedTest](https://github.com/XIU2/CloudflareSpeedTest)）。


> 📌 **分支说明**：
> - `main`（当前）：全平台源码与统一 Releases 构建
> - [`openwrt`](https://github.com/xbajiu/CloudFastDDNS/tree/openwrt)：OpenWrt 包与现代 JS LuCI 界面源码（`luci-app-cloudfastddns`）
> - [`docker`](https://github.com/xbajiu/CloudFastDDNS/tree/docker)：Docker 容器镜像（`xbajiu/cloudfastddns`）

---

## 📦 下载与运行

前往 **[Releases](../../releases)** 下载对应版本（OpenWrt 安装包已合入简体中文翻译，只需 2 个文件）：

| 平台 | 文件 | 使用方式 |
| :--- | :--- | :--- |
| **Windows (x86_64 / ARM64)** | `cloudfastddns_windows_*.zip` | 解压双击 `start.bat` 或运行 `cloudfastddns.exe` |
| **Linux / Armbian (x86_64 / ARM64 / ARMv7)** | `cloudfastddns_linux_*.tar.gz` | 解压运行 `./cloudfastddns` 或 `sudo ./install-systemd.sh` |
| **OpenWrt 24.10 及更早 (`.ipk`)** | `openwrt_cloudfastddns_<架构>.ipk` + `luci-app-cloudfastddns.ipk` | `opkg install /tmp/openwrt_cloudfastddns_*.ipk /tmp/luci-app-cloudfastddns.ipk` |
| **OpenWrt 25.12+ (`.apk`)** | `openwrt_cloudfastddns_<架构>.apk` + `luci-app-cloudfastddns.apk` | `apk add --allow-untrusted /tmp/openwrt_cloudfastddns_*.apk /tmp/luci-app-cloudfastddns.apk` |
| **Docker** | `xbajiu/cloudfastddns:latest` | `docker run -d -p 9909:9909 -v /opt/cloudfastddns:/opt/cloudfastddns xbajiu/cloudfastddns:latest` |

> OpenWrt 支持架构：`x86_64`、`aarch64_generic`、`aarch64_cortex-a53`、`arm_cortex-a7_neon-vfpv4`、`mipsel_24kc`。

浏览器打开 `http://<设备IP>:9909` 即可配置 Cloudflare API、DDNS 域名、Hosts 同步及推送通道。若开启「同步更新到 Hosts」，Windows 需以管理员权限运行，Linux / OpenWrt 需具备写 `/etc/hosts` 权限。

### 默认用户名和密码都是admin

---

## ⚙️ 命令行参数与目录文件

```text
cloudfastddns [选项]
  -port int        Web 控制台监听端口 (默认读取 PORT，或 9909)
  -host string     监听地址 (默认读取 HOST，或 0.0.0.0)
  -data-dir string 数据与配置目录 (默认读取 DATA_DIR，或程序所在目录)
  -run-once        执行一次测速与 DDNS 更新后直接退出
  -init-only       仅初始化配置并下载 cfst 后退出
  -version         显示版本与架构信息
```

| 数据目录文件 | 说明 |
| :--- | :--- |
| `config.conf` | 主配置文件（与 Web 控制台互通） |
| `run.log` | 运行日志 |
| `.ran_before` | `cfst` 首次初始化标记 |
| `cf_ddns/cfst` (`cfst.exe`) | 运行期自动下载的测速核心 |
| `cf_ddns/result.csv` | 最新测速完整结果 |
| `cf_ddns/ip.txt` / `ipv6.txt` | IPv4 / IPv6 优选 IP 段 |
