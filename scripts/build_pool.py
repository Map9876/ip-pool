#!/usr/bin/env python3
"""IP 池配置生成器 —— 固定出口名 + 后台自动测速切换。

设计（2026-12-23）：
  - 对外只暴露一个固定组名（SEA / TW / JP ...），下游代码永远连这个名字
  - 组内 url-test 每 60s 自动测速，自动切到最快的可用节点
  - 失效节点自动降权，不需要人工干预
  - 订阅从 GitHub 定时拉取，节点池自动更新

用法:
  python3 build_pool.py SEA 17940 9140
  python3 build_pool.py TW  17920 9120
  python3 build_pool.py JP  17930 9130
"""
import os
import re
import sys

import yaml

HERE = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
SRC_DIR = os.path.join(HERE, "subscriptions")

# 地区关键词（节点名匹配）
REGIONS = {
    "SEA": ["泰国", "泰國", "thailand", "🇹🇭", "bangkok", "曼谷",
            "马来西亚", "馬來西亞", "malaysia", "🇲🇾", "kuala",
            "印尼", "印度尼西亚", "indonesia", "🇮🇩", "jakarta",
            "菲律宾", "菲律賓", "philippines", "🇵🇭", "manila",
            "新加坡", "singapore", "🇸🇬",
            "越南", "vietnam", "🇻🇳"],
    "TW": ["台湾", "台灣", "taiwan", "🇹🇼", "taipei", "台北"],
    "JP": ["日本", "japan", "🇯🇵", "tokyo", "東京", "osaka", "大阪"],
    "SG": ["新加坡", "singapore", "🇸🇬"],
    "US": ["美国", "美國", "united states", "🇺🇸", "usa"],
    "HK": ["香港", "hong kong", "🇭🇰"],
}

# 测速目标：默认用 ipinfo（通用）；可按地区覆盖
TEST_URL = os.environ.get("IP_POOL_TEST_URL", "https://ipinfo.io/json")
TEST_INTERVAL = int(os.environ.get("IP_POOL_INTERVAL", "60"))
TOLERANCE = int(os.environ.get("IP_POOL_TOLERANCE", "80"))


def match_region(name, region):
    n = name.lower()
    for kw in REGIONS[region]:
        if kw in n:
            return True
    if region in ("TW", "JP", "SG", "HK", "US"):
        return re.search(rf"(^|[\s_|/\-]){region.lower()}([\s_|/\-]|\d|$)", n) is not None
    return False


def main():
    region = sys.argv[1] if len(sys.argv) > 1 else "SEA"
    port = int(sys.argv[2]) if len(sys.argv) > 2 else 17940
    ctrl = int(sys.argv[3]) if len(sys.argv) > 3 else 9140
    if region not in REGIONS:
        print(f"未知地区 {region}，可选: {list(REGIONS)}", file=sys.stderr)
        sys.exit(1)

    proxies, seen = [], set()
    if os.path.isdir(SRC_DIR):
        for fn in sorted(os.listdir(SRC_DIR)):
            p = os.path.join(SRC_DIR, fn)
            if not os.path.isfile(p):
                continue
            try:
                doc = yaml.safe_load(open(p, encoding="utf-8"))
            except Exception:
                continue
            if not isinstance(doc, dict):
                continue
            for pr in (doc.get("proxies") or []):
                if not isinstance(pr, dict):
                    continue
                name = str(pr.get("name", ""))
                if not match_region(name, region):
                    continue
                key = (pr.get("type"), pr.get("server"), pr.get("port"))
                if key in seen:
                    continue
                seen.add(key)
                pr = dict(pr)
                pr["name"] = f"{region}{len(proxies) + 1:02d}"
                proxies.append(pr)

    if not proxies:
        print(f"no {region} nodes found", file=sys.stderr)
        sys.exit(1)

    names = [p["name"] for p in proxies]
    cfg = {
        "mixed-port": port,
        "allow-lan": False,
        "mode": "rule",
        "log-level": "warning",
        "external-controller": f"127.0.0.1:{ctrl}",
        "dns": {
            "enable": True,
            "enhanced-mode": "fake-ip",
            "nameserver": ["8.8.8.8", "1.1.1.1"],
        },
        "proxies": proxies,
        "proxy-groups": [
            {
                "name": f"{region}-AUTO",
                "type": "url-test",
                "url": TEST_URL,
                "interval": TEST_INTERVAL,
                "tolerance": TOLERANCE,
                "lazy": False,
                "proxies": names,
            },
            {
                "name": region,
                "type": "select",
                "proxies": [f"{region}-AUTO"] + names,
            },
        ],
        "rules": [f"MATCH,{region}"],
    }

    out = os.path.join(HERE, f"config_{region}.yaml")
    with open(out, "w", encoding="utf-8") as f:
        yaml.safe_dump(cfg, f, allow_unicode=True, sort_keys=False)
    print(f"wrote {out}: {len(proxies)} {region} nodes, port={port}, ctrl={ctrl}")


if __name__ == "__main__":
    main()
