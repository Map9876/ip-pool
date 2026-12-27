#!/usr/bin/env python3
"""从 GitHub 拉取免费节点订阅（多平台通用）。

用法:
  python3 fetch_subs.py              # 拉取全部订阅
  python3 fetch_subs.py --check      # 只检查哪些源可用
"""
import os
import sys
import urllib.request

HERE = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
SUB_DIR = os.path.join(HERE, "subscriptions")

# 已验证可用的 clash 订阅源（随上游每天更新）
SOURCES = {
    "ermaozi_clash.yml": "https://raw.githubusercontent.com/ermaozi/get_subscribe/main/subscribe/clash.yml",
    "ripaojiedian_clash": "https://raw.githubusercontent.com/ripaojiedian/freenode/main/clash",
    "peasoft_list.yml": "https://raw.githubusercontent.com/peasoft/NoMoreWalls/master/list.yml",
    "chengaopan_list.yml": "https://raw.githubusercontent.com/chengaopan/AutoMergePublicNodes/master/list.yml",
    "zhangkai_speednodes.yaml": "https://raw.githubusercontent.com/zhangkaiitugithub/passcro/main/speednodes.yaml",
    "anaer_clash.yaml": "https://raw.githubusercontent.com/anaer/Sub/main/clash.yaml",
}


def fetch(name, url, timeout=30):
    try:
        req = urllib.request.Request(url, headers={"User-Agent": "Mozilla/5.0"})
        data = urllib.request.urlopen(req, timeout=timeout).read()
        if len(data) < 100:
            return None
        return data
    except Exception as e:
        print(f"FAIL {name}: {e}", file=sys.stderr)
        return None


def main():
    os.makedirs(SUB_DIR, exist_ok=True)
    ok = fail = 0
    for name, url in SOURCES.items():
        data = fetch(name, url)
        if data is None:
            fail += 1
            continue
        with open(os.path.join(SUB_DIR, name), "wb") as f:
            f.write(data)
        print(f"ok   {name} {len(data)}B")
        ok += 1
    print(f"\n拉取完成: {ok} 成功, {fail} 失败")
    return 0 if ok else 1


if __name__ == "__main__":
    sys.exit(main())
