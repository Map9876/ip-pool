# ip-pool

**全自动代理池**：单端口 + YAML 分组切换地区。Go 单二进制，多平台可用。

## 用法（就一个命令）

```bash
./ippool            # 全自动：拉订阅 → 建配置 → 启动 → 每10分钟刷新/失效自愈
./ippool TH         # 切换当前地区（TH/MY/ID/PH/SG/VN/TW/JP/HK/US）
./ippool status     # 查看状态
./ippool stop       # 停止
```

## 工作原理

- **一个端口**：`http://127.0.0.1:17940`（mihomo 控制端口 `127.0.0.1:9140`）
- **YAML 分组**：每个地区一个 `url-test` 组（`TH-AUTO`、`SG-AUTO`…），
  顶层 `PROXY` 选择组决定当前用哪个地区 —— 相当于 Clash GUI 里点按钮
- **全自动**：
  - 首次启动自动拉取 6 个 GitHub 订阅源（直连失败自动走镜像）
  - 每 10 分钟自动重新拉订阅、重建配置、热重载
  - 每轮检查各地区是否可用；某地区全部失效 → 立即重新拉取，最多重试 3 次
  - mihomo 进程挂了自动重启
  - 记住上次选的地区，重载后自动恢复

## 地区

| 名称 | 含义 | 组名 |
|---|---|---|
| TH | 泰国 | TH-AUTO |
| MY | 马来西亚 | MY-AUTO |
| ID | 印尼 | ID-AUTO |
| PH | 菲律宾 | PH-AUTO |
| SG | 新加坡 | SG-AUTO |
| VN | 越南 | VN-AUTO |
| TW | 台湾 | TW-AUTO |
| JP | 日本 | JP-AUTO |
| HK | 香港 | HK-AUTO |
| US | 美国 | US-AUTO |

每个地区最多取 40 个节点，避免测速过慢。

## 下载

`dist/` 目录：

| 平台 | 文件 |
|---|---|
| Linux x86_64 | `ippool_linux_amd64` |
| Linux arm64（Termux） | `ippool_linux_arm64` |
| Windows | `ippool_windows_amd64.exe` |
| macOS Intel | `ippool_darwin_amd64` |
| macOS Apple Silicon | `ippool_darwin_arm64` |

## 依赖

同目录放 `mihomo`（Windows 为 `mihomo.exe`），或设置环境变量 `MIHOMO_BIN`。

可选环境变量：
- `IPPOOL_DIR`：工作目录（默认二进制所在目录）
- `MIHOMO_BIN`：mihomo 路径
- `IPPOOL_INTERVAL_MIN`：刷新间隔分钟（默认 10）
