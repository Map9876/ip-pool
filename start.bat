@echo off
chcp 65001 >nul
echo === ip-pool 全自动启动 ===
if not exist "mihomo.exe" if not exist "mihomo" (
  echo [警告] 目录里没有 mihomo.exe，请下载放到同目录或设置 MIHOMO_BIN
)
ippool_windows_amd64.exe
pause
