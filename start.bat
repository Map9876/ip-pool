@echo off
chcp 65001 >nul
echo === ip-pool Windows 启动 ===

REM 检查 python
where python >nul 2>nul
if errorlevel 1 (
  echo [错误] 找不到 python，请先安装 Python 3
  pause
  exit /b 1
)

REM 检查 mihomo
if not exist "mihomo.exe" (
  if not exist "mihomo" (
    echo [警告] 项目目录没有 mihomo.exe
    echo        请下载 mihomo 放到项目目录，或设置 MIHOMO_BIN 环境变量
  )
)

echo.
echo 1/3 拉取订阅...
python scripts\fetch_subs.py

echo.
echo 2/3 生成配置...
python scripts\build_pool.py SEA 17940 9140
python scripts\build_pool.py TW 17920 9120

echo.
echo 3/3 启动...
python scripts\pool.py start SEA
python scripts\pool.py start TW

echo.
python scripts\pool.py status

echo.
echo === 完成 ===
echo 代理地址: http://127.0.0.1:17940 (SEA) / http://127.0.0.1:17920 (TW)
echo 模拟器里设置代理为 127.0.0.1:17940 即可
pause
