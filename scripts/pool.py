#!/usr/bin/env python3
"""IP 池主控 —— 启动 / 停止 / 状态 / 刷新（多平台通用）。

用法:
  python3 pool.py start SEA          # 启动东南亚池（默认 17940）
  python3 pool.py start TW 17920 9120
  python3 pool.py stop SEA
  python3 pool.py status
  python3 pool.py refresh            # 拉订阅 + 重建配置 + 热重载
  python3 pool.py watch              # 守护：定时刷新 + 自动切换
"""
import json
import os
import subprocess
import sys
import time
import urllib.request

HERE = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
SCRIPTS = os.path.join(HERE, "scripts")

# 默认端口表
DEFAULT_PORTS = {
    "SEA": (17940, 9140),
    "TW": (17920, 9120),
    "JP": (17930, 9130),
    "SG": (17950, 9150),
    "US": (17960, 9160),
    "HK": (17970, 9170),
}

MIHOMO_CANDIDATES = [
    os.environ.get("MIHOMO_BIN", ""),
    os.path.join(HERE, "mihomo"),
    os.path.join(HERE, "mihomo.exe"),
    "/workspace/mihomo",
    "mihomo",
]


def find_mihomo():
    for p in MIHOMO_CANDIDATES:
        if not p:
            continue
        if os.path.isabs(p) and os.path.exists(p):
            return p
        # PATH 里找
        from shutil import which
        w = which(p)
        if w:
            return w
    return None


def ctrl_get(ctrl, path):
    try:
        return json.load(urllib.request.urlopen(f"http://127.0.0.1:{ctrl}{path}", timeout=5))
    except Exception:
        return None


def ctrl_put(ctrl, path, data):
    try:
        urllib.request.urlopen(urllib.request.Request(
            f"http://127.0.0.1:{ctrl}{path}",
            data=json.dumps(data).encode(),
            headers={"Content-Type": "application/json"}, method="PUT"), timeout=5)
        return True
    except Exception:
        return False


def is_running(ctrl):
    return ctrl_get(ctrl, "/version") is not None


def start(region, port=None, ctrl=None):
    dp, dc = DEFAULT_PORTS.get(region, (17940, 9140))
    port = port or dp
    ctrl = ctrl or dc

    if is_running(ctrl):
        print(f"{region} 已在运行 (ctrl {ctrl})")
        return 0

    mihomo = find_mihomo()
    if not mihomo:
        print("找不到 mihomo 可执行文件，请设置 MIHOMO_BIN 或放到项目目录", file=sys.stderr)
        return 1

    cfg = os.path.join(HERE, f"config_{region}.yaml")
    if not os.path.exists(cfg):
        print(f"配置不存在: {cfg}（先跑 refresh）", file=sys.stderr)
        return 1

    log = os.path.join(HERE, f"mihomo_{region}.log")
    with open(log, "ab") as lf:
        subprocess.Popen([mihomo, "-d", HERE, "-f", cfg],
                         stdout=lf, stderr=lf, start_new_session=True)

    for _ in range(20):
        time.sleep(1)
        if is_running(ctrl):
            print(f"{region} 已启动: 代理端口 {port}, 控制端口 {ctrl}")
            return 0
    print(f"{region} 启动超时，看日志 {log}", file=sys.stderr)
    return 1


def stop(region):
    dp, dc = DEFAULT_PORTS.get(region, (17940, 9140))
    # mihomo 没有优雅停止接口，按端口找进程
    try:
        out = subprocess.run(["pgrep", "-f", f"config_{region}.yaml"],
                             capture_output=True, text=True).stdout.split()
        for pid in out:
            os.kill(int(pid), 15)
        print(f"{region} 已停止 ({len(out)} 进程)")
    except Exception as e:
        print(f"停止失败: {e}", file=sys.stderr)


def status():
    for region, (port, ctrl) in DEFAULT_PORTS.items():
        if not is_running(ctrl):
            continue
        g = ctrl_get(ctrl, f"/proxies/{region}-AUTO") or {}
        now = g.get("now", "?")
        print(f"  {region:4} port={port} ctrl={ctrl} 当前节点={now}")


def refresh():
    """拉订阅 → 重建所有配置 → 热重载"""
    subprocess.run([sys.executable, os.path.join(SCRIPTS, "fetch_subs.py")])
    for region, (port, ctrl) in DEFAULT_PORTS.items():
        r = subprocess.run([sys.executable, os.path.join(SCRIPTS, "build_pool.py"),
                            region, str(port), str(ctrl)], capture_output=True, text=True)
        print(r.stdout.strip() or r.stderr.strip())
        if is_running(ctrl):
            ok = ctrl_put(ctrl, "/configs", {"path": os.path.join(HERE, f"config_{region}.yaml")})
            print(f"  reload {region}: {'ok' if ok else 'fail'}")


def watch(interval=1800):
    """守护：定时刷新 + 节点失效自动切换"""
    while True:
        try:
            refresh()
        except Exception as e:
            print(f"refresh 失败: {e}", file=sys.stderr)
        time.sleep(interval)


if __name__ == "__main__":
    cmd = sys.argv[1] if len(sys.argv) > 1 else "status"
    if cmd == "start":
        sys.exit(start(sys.argv[2] if len(sys.argv) > 2 else "SEA",
                       int(sys.argv[3]) if len(sys.argv) > 3 else None,
                       int(sys.argv[4]) if len(sys.argv) > 4 else None))
    elif cmd == "stop":
        stop(sys.argv[2] if len(sys.argv) > 2 else "SEA")
    elif cmd == "status":
        status()
    elif cmd == "refresh":
        refresh()
    elif cmd == "watch":
        watch(int(sys.argv[2]) if len(sys.argv) > 2 else 1800)
    else:
        print(__doc__)
