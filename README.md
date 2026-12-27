# ip-pool

**固定出口名 + 后台自动测速切换** 的代理池。多平台可用（Linux / macOS / Windows）。

## 它解决什么问题

- 免费节点会过期 → **自动从 GitHub 拉订阅，定时更新**
- 节点会挂 → **每 60s 自动测速，自动切到最快的可用节点**
- 下游代码不想关心节点 → **只连固定名字**（`SEA` / `TW` / `JP` ...）

```
你的程序 ──► http://127.0.0.1:17940  (SEA 池)
                  │
                  └─► mihomo 后台自动测速 ──► 泰国/马来/印尼/... 节点
```

## 快速开始

```bash
# 1. 拉订阅（从 GitHub 6 个源）
python3 scripts/fetch_subs.py

# 2. 生成配置（按地区筛节点）
python3 scripts/build_pool.py SEA 17940 9140

# 3. 启动
python3 scripts/pool.py start SEA

# 4. 检查状态
python3 scripts/pool.py status
```

## 常用命令

| 命令 | 作用 |
|---|---|
| `python3 scripts/pool.py start SEA` | 启动东南亚池（端口 17940） |
| `python3 scripts/pool.py start TW 17920 9120` | 启动台湾池 |
| `python3 scripts/pool.py status` | 看各池当前节点 |
| `python3 scripts/pool.py refresh` | 拉订阅 + 重建配置 + 热重载 |
| `python3 scripts/pool.py watch` | 守护：每 30 分钟自动刷新 |

## 地区与端口

| 地区 | 代理端口 | 控制端口 | 说明 |
|---|---|---|---|
| `SEA` | 17940 | 9140 | 东南亚（泰国/马来/印尼/菲律宾/新加坡/越南） |
| `TW` | 17920 | 9120 | 台湾 |
| `JP` | 17930 | 9130 | 日本 |
| `SG` | 17950 | 9150 | 新加坡 |
| `US` | 17960 | 9160 | 美国 |
| `HK` | 17970 | 9170 | 香港 |

## 怎么用（下游代码）

```python
import requests
r = requests.get("https://example.com", proxies={"https": "http://127.0.0.1:17940"})
```

**只需要连端口，节点自动换。**

## 在 Windows 上用（MuMu 模拟器场景）

1. 下载 `mihomo.exe` 放到项目目录（或设置 `MIHOMO_BIN` 环境变量）
2. 装 Python 3
3. 跑 `python scripts\pool.py start SEA`
4. 模拟器里设置代理 `127.0.0.1:17940`

**注意**：MuMu 模拟器在宿主机上，`127.0.0.1` 指向宿主机，所以直接能用。

## 文件说明

```
ip-pool/
├── scripts/
│   ├── fetch_subs.py    # 从 GitHub 拉订阅
│   ├── build_pool.py    # 生成 mihomo 配置（固定出口名 + url-test）
│   └── pool.py          # 主控：start/stop/status/refresh/watch
├── subscriptions/       # 订阅缓存（自动拉取）
├── config_*.yaml        # 生成的配置
└── README.md
```

## 原理

**固定出口名**：mihomo 的 `proxy-groups` 里建一个 `select` 组叫 `SEA`，里面只有一个成员 `SEA-AUTO`（`url-test` 组）。

```yaml
proxy-groups:
  - name: SEA-AUTO        # 自动测速组
    type: url-test
    url: https://ipinfo.io/json
    interval: 60          # 60 秒测一次
    tolerance: 80         # 新节点快 80ms 以上才切
    lazy: false           # 不懒加载，始终在测
    proxies: [SEA01, SEA02, ...]
  - name: SEA             # 对外固定名
    type: select
    proxies: [SEA-AUTO, SEA01, ...]
```

下游连 `SEA` → 实际走 `SEA-AUTO` → 每 60s 自动挑最快的节点。

## 订阅源

| 源 | 地址 |
|---|---|
| ermaozi | `raw.githubusercontent.com/ermaozi/get_subscribe/main/subscribe/clash.yml` |
| ripaojiedian | `raw.githubusercontent.com/ripaojiedian/freenode/main/clash` |
| peasoft | `raw.githubusercontent.com/peasoft/NoMoreWalls/master/list.yml` |
| chengaopan | `raw.githubusercontent.com/chengaopan/AutoMergePublicNodes/master/list.yml` |
| zhangkai | `raw.githubusercontent.com/zhangkaiitugithub/passcro/main/speednodes.yaml` |
| anaer | `raw.githubusercontent.com/anaer/Sub/main/clash.yaml` |

## 环境变量

| 变量 | 默认 | 说明 |
|---|---|---|
| `MIHOMO_BIN` | 自动找 | mihomo 可执行文件路径 |
| `IP_POOL_TEST_URL` | `https://ipinfo.io/json` | 测速目标 |
| `IP_POOL_INTERVAL` | `60` | 测速间隔（秒） |
| `IP_POOL_TOLERANCE` | `80` | 切换阈值（毫秒） |

## 注意

- 免费节点质量参差，**自动测速会挑最快的**，但偶尔抖动正常
- 订阅源可能失效，`fetch_subs.py` 会跳过失败的源
- 端口被占用时改参数（`build_pool.py SEA 17940 9140` 换端口）
