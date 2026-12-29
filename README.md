# ip-pool

**固定出口名 + 后台自动测速切换** 的代理池。Go 单二进制，多平台可用。

## 它解决什么问题

- 免费节点会过期 → **自动从 GitHub 拉订阅，定时更新**
- 节点会挂 → **每 60s 自动测速，自动切到最快的可用节点**
- 下游代码不想关心节点 → **只连固定端口**（每个地区一个）

```
你的程序 ──► http://127.0.0.1:17941  (泰国)
         ──► http://127.0.0.1:17942  (马来西亚)
         ──► http://127.0.0.1:17945  (新加坡)
         ──► http://127.0.0.1:17947  (台湾)
                   │
                   └─► 后台自动测速 ──► 该地区的节点池
```

## 地区与端口

| 地区 | 代理端口 | 控制端口 |
|---|---|---|
| `TH` 泰国 | 17941 | 9141 |
| `MY` 马来西亚 | 17942 | 9142 |
| `ID` 印尼 | 17943 | 9143 |
| `PH` 菲律宾 | 17944 | 9144 |
| `SG` 新加坡 | 17945 | 9145 |
| `VN` 越南 | 17946 | 9146 |
| `TW` 台湾 | 17947 | 9147 |
| `JP` 日本 | 17948 | 9148 |
| `HK` 香港 | 17949 | 9149 |
| `US` 美国 | 17950 | 9150 |

**每个地区一个端口，背后是「自动」节点池**（后台测速切换，不用手动选节点）。

## 下载

`dist/` 目录里是编译好的二进制：

| 平台 | 文件 |
|---|---|
| Linux x86_64 | `ippool_linux_amd64` |
| **Linux arm64（Termux）** | `ippool_linux_arm64` |
| Windows | `ippool_windows_amd64.exe` |
| macOS Intel | `ippool_darwin_amd64` |
| macOS Apple Silicon | `ippool_darwin_arm64` |

## 快速开始

```bash
# 1. 拉订阅（从 GitHub 6 个源）
./ippool fetch

# 2. 生成配置（按地区筛节点）
./ippool build

# 3. 启动（默认全部地区）
./ippool start

# 或者只启动某几个
./ippool start TH SG TW

# 4. 看状态
./ippool status
```

## 命令

| 命令 | 作用 |
|---|---|
| `ippool fetch` | 拉 GitHub 订阅 |
| `ippool build [地区...]` | 生成配置（默认全部） |
| `ippool start [地区...]` | 启动 mihomo 子进程 |
| `ippool stop [地区...]` | 停止 |
| `ippool status` | 看各池当前节点 |
| `ippool refresh` | 拉订阅 + 重建 + 热重载 |
| `ippool watch [分钟]` | 守护：定时 refresh（默认 30） |
| `ippool list` | 列出所有地区及端口 |

## 在 Windows 上用（MuMu 模拟器场景）

1. 下载 `ippool_windows_amd64.exe` 和 `mihomo.exe`（mihomo 官方 release）
2. 放到同一目录
3. 跑：
   ```
   ippool_windows_amd64.exe fetch
   ippool_windows_amd64.exe build
   ippool_windows_amd64.exe start
   ```
4. 模拟器里设代理 `127.0.0.1:17941`（泰国）或你要的地区

**模拟器在宿主机上，`127.0.0.1` 直接指向宿主机** —— 符合你说的「连 127.0.0.1 比较安全」。

## 在 Termux 上用

```bash
pkg install mihomo   # 或下载 linux_arm64 的 mihomo
chmod +x ippool_linux_arm64
./ippool_linux_arm64 fetch
./ippool_linux_arm64 build
./ippool_linux_arm64 start TH SG
```

## 原理

**固定出口名**：mihomo 的 `proxy-groups` 里建一个 `select` 组叫 `TH`，里面只有一个成员 `TH-AUTO`（`url-test` 组）。

```yaml
proxy-groups:
  - name: TH-AUTO        # 自动测速组
    type: url-test
    url: https://ipinfo.io/json
    interval: 60          # 60 秒测一次
    tolerance: 80         # 新节点快 80ms 以上才切
    lazy: false           # 不懒加载，始终在测
    proxies: [TH01, TH02, ...]
  - name: TH             # 对外固定名
    type: select
    proxies: [TH-AUTO, TH01, ...]
```

下游连 `TH` 端口 → 实际走 `TH-AUTO` → 每 60s 自动挑最快的节点。

**为什么不能靠改 yaml 换节点**：yaml 里节点 IP 是固定的。所以程序**动态维护节点池** —— 定时拉新订阅、重建配置、热重载 mihomo。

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
| `MIHOMO_BIN` | 同目录 `mihomo` | mihomo 可执行文件路径 |
| `IPPOOL_DIR` | 二进制所在目录 | 配置/订阅/日志存放目录 |

## 文件结构

```
ip-pool/
├── cmd/ippool/main.go      # 主程序
├── internal/
│   ├── subs.go             # 订阅拉取 + 节点解析
│   └── region.go           # 地区筛选 + 配置生成
├── dist/                   # 多平台二进制
├── subscriptions/          # 订阅缓存（自动拉取）
├── config_*.yaml           # 生成的配置
└── README.md
```

## 编译

```bash
go build -o ippool ./cmd/ippool

# 交叉编译
GOOS=linux GOARCH=arm64 go build -o dist/ippool_linux_arm64 ./cmd/ippool
GOOS=windows GOARCH=amd64 go build -o dist/ippool_windows_amd64.exe ./cmd/ippool
```

## 注意

- 免费节点质量参差，**自动测速会挑最快的**，但偶尔抖动正常
- 订阅源可能失效，`fetch` 会跳过失败的源
- 某地区节点为 0 时会跳过（如 ID 印尼目前没节点）
- 端口被占用时改 `internal/region.go` 里的 Port
