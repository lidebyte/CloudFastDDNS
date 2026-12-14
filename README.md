# 🌐 CloudFastDDNS

Docker 版 Cloudflare 优选 IP 自动 DDNS 工具：定时测速挑选最快的 IPv4 / IPv6 / 反代 IP，自动更新 Cloudflare、DNSPod 解析或本地 `/etc/hosts`，并通过 Web 控制台配置、多渠道推送结果。

基于 [XIU2/CloudflareSpeedTest](https://github.com/XIU2/CloudflareSpeedTest)（`cfst`）与 [lee1080/CloudflareSpeedTestDDNS](https://github.com/lee1080/CloudflareSpeedTestDDNS) 改造。

## ✨ 功能

- **Web 控制台**（端口 `9909`）：配置、运行、停止、实时日志、优选结果一键复制，支持深色 / 浅色主题
- **自动测速**：适配新版 `cfst`（amd64 / arm64 / mips64），首次启动按需下载并持久化，支持 GitHub 代理与失败回退直连
- **Cloudflare DDNS**：支持单 IP 与一域名多 IP，自动识别根域名、多级子域名和跨 Zone 域名；确认有有效优选 IP 后才更新旧记录，避免误删解析
- **DNSPod DDNS**：自动拆分主域与子域，支持 `.eu.org` 等多级后缀域名
- **定时与推送**：`crond` 定时运行；支持 Telegram、PushPlus、Server 酱、PushDeer、企业微信、Synology Chat

## 🐳 快速部署

Docker（推荐，支持 `linux/amd64` 与 `linux/arm64`）：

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

或从源码用 Docker Compose 构建：

```bash
git clone https://github.com/xbajiu/CloudFastDDNS.git
cd CloudFastDDNS
docker compose up -d --build
```

启动后打开 `http://<服务器IP>:9909`，在控制台填写域名与 DNS 凭证，保存并运行即可。

## 📁 数据与环境变量

持久化数据统一在宿主机 `/opt/cloudfastddns`：

| 路径 / 变量 | 说明 |
| :--- | :--- |
| `config.conf` | 主配置文件，Web 与手动修改实时互通 |
| `run.log` | 运行日志 |
| `cf_ddns/cfst`、`cf_ddns/result.csv` | 测速程序与最新测速结果 |
| `cf_ddns/ip.txt` / `ipv6.txt` | 优选 IP 段，可自定义编辑 |
| `TZ` / `PORT` / `DATA_DIR` | 时区（默认 `Asia/Shanghai`）/ 控制台端口（`9909`）/ 数据目录 |

## ❓ 常见问题

- **测速进度没到 100% 就结束？** 配置了下载速度下限 `CFST_SL`（默认 5 MB/s）时，只有达标 IP 计入进度；未到 100% 说明达标数量不足，测速本身已完成，可调低 `CFST_SL` 或放宽延迟上限 `CFST_TL`。
- **Cloudflare 认证失败？** 填账号邮箱（`x_email`）和 **Global API Key**（`api_key`），不要填区域 API Token；Zone ID 会自动获取。
- **首次下载 `cfst` 慢或失败？** 在控制台修改 `PROXY`（如 `https://gh-proxy.com/`、留空直连），保存后重启容器或手动运行一次。

## 💖 打赏支持

如果本项目对你有帮助，欢迎请作者喝杯咖啡 😄

<img src="https://raw.githubusercontent.com/xbajiu/CloudFastDDNS/main/images/img.jpeg" alt="打赏二维码" width="280" />
