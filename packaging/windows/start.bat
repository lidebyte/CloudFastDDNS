@echo off
chcp 65001 >nul
cd /d "%~dp0"
echo ======================================================
echo   CloudFastDDNS Web 控制台正在启动...
echo   浏览器访问: http://127.0.0.1:9909
echo   如需同步更新系统 Hosts，请右键“以管理员身份运行”
echo   按 Ctrl+C 可停止服务
echo ======================================================
"%~dp0cloudfastddns.exe" -port 9909
pause
