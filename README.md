# mech-notice —— 击杀播报器（Go 版）

同时订阅**两个独立战场**的击杀事件，往本群各发一条消息，尾巴接一句 `sarcasm.yaml` 的嘲讽，
每条消息前面写清是哪台服务器：

| 服务器 | 地址 | 后端 |
| --- | --- | --- |
| `nic` 服 | `https://mech.flake.run/events/kills` | nicball 的服，走 Cloudflare 入口 |
| `SenseT` 服 | `http://mech-battle-backend.mech.svc.cluster.local:8010/events/kills` | T老湿 自己的 k3s，Kestrel/C# 后端 |

> ⚠️ 裸服务名 `mech-battle-backend` 在 hermes 命名空间解析不到（`curl exit=6`），
> 必须写全 `mech-battle-backend.mech.svc.cluster.local`（实解析到 `10.43.20.30`）。

> nic 的 frp/stunnel 入口（`https://d156038c7eb3.ofalias.net:44100`）曾是**同一个后端**：
> 心跳 tick 完全相同、`index.html` md5 一致 —— 那是旧架构。现在两个入口/两台服是不同战场，
> 各自独立播报，去重只在本路内生效。

契约来源：`senseab/mech` 仓库 `docs/product/interfaces/kills_sse.md`（核对版本 1.49.1 / 2026-12-03）。

## 文件

- `main.go` / `config/` / `mech/` / `tgbot/` —— Go 版实现
- `config.yaml` —— 主配置（Telegram、流列表、翻译覆盖等）
- `sarcasm.yaml` —— 嘲讽库（68 条，顶层键为 `sarcasms`）
- `config.yaml` 中的 `sarcasm_file` 指定嘲讽库路径（相对配置文件目录解析，也支持绝对路径）
- `run.sh` —— 启停脚本：`./run.sh start|stop|status|log`
- `notifier.out` —— 后台运行时捕获的 console 日志
- `kill_notifier.py` / `sarcasm.txt` —— 旧 Python 版本，保留备查

## 配置

示例 `config.yaml`：

```yaml
telegram:
  api_base: "https://tgapi.wetofu.me"
  chat_id: -1001067573593
  token_env: "TELEGRAM_BOT_TOKEN"
  proxy: ""
  retry: 3
  send_interval_seconds: 1.2

sarcasm_file: "sarcasm.yaml"

streams:
  - name: nic
    url: "https://mech.flake.run/events/kills"
    verify_tls: true
  - name: SenseT
    url: "http://mech-battle-backend.mech.svc.cluster.local:8010/events/kills"
    verify_tls: true

# 可选：覆盖内置翻译表（不写则用内置默认值）
units: {}
weapons: {}
```

- `verify_tls` 省略时默认为 `true`；自签证书端点可设为 `false`。
- `units` / `weapons` 覆盖项会合并到内置翻译表，客户端支持未列出的武器原样输出。
- Token **只从环境变量读取**，默认变量名 `TELEGRAM_BOT_TOKEN`，可通过 `token_env` 修改；不落盘、不进日志。

## 行为

- 流：`GET /events/kills`，`Content-Type: text/event-stream`；连上先收 `: mech kills`，
  击杀帧是 `data: {...}`，静默 15 s 一条 `: tick N`。只读单行 `data:`，注释行忽略。
- 断线自动重连（指数退避 3 s → 60 s）。**不补发历史**，重连等于重新开始。
- 空服时服务器暂停，`tick` 不动、只有心跳 —— 没人玩就没消息，这是设计。
- 消息格式（一句到底）：
  `【服务器服】Oops！【被击杀者】被【击杀者】用【武器】击杀了……【随机一句嘲讽】`
  - **只播报玩家被击杀**（`killed.is_player == true`）；玩家打 AI/建筑的击杀不推群，
    但原始 JSON 照样进日志
  - 被击杀者/击杀者：玩家写呼号，AI 写驾驶员名；**AI 一侧加「·AI」后缀**
    （`Asakura(机甲·AI)`、`反坦克兵·AI`），玩家一侧不加 —— 依据是 `is_player`，
    流里没有阵营字段（契约第 8 节明确不提供）
  - 武器名映射成中文：`105mm smoothbore` → 「105mm 滑膛炮」、`top-attack ir atgm` → 「红外攻顶导弹」、
    `loitering munition` → 「巡飞弹」等；**表里没有的一律原样输出**
  - 距离：`在3130.1m外` 插在武器后面；`distance == -1`（没有发射点可量）时整段省略，
    不当 0 米处理。单位是米，界面显示千米是界面自己的事
- 每条之间至少停 1.2 s，避免群限速。
- 日志使用 Go 标准库 `log` 直接输出到 console（后台运行时由 `run.sh` 重定向到 `notifier.out`）。

## 跑

```bash
cd /opt/data/workspace/mech-notice
export TELEGRAM_BOT_TOKEN="..."   # 必须从环境变量提供
./run.sh start                    # 后台常驻
./run.sh status
./run.sh log
```

也可以直接构建运行：

```bash
go build -o mech-notice-bot .
./mech-notice-bot --config config.yaml
```

自检 / 调试：

```bash
export TELEGRAM_BOT_TOKEN="..."
./mech-notice-bot --config config.yaml --once-test   # 往群里发一条链路自检
./mech-notice-bot --config config.yaml --dry-run     # 只打日志不发送
MECH_CONFIG=/path/to/config.yaml ./run.sh start      # 指定配置文件
```

## Docker / Kubernetes

- `Dockerfile` 为多阶段构建，最终镜像 `FROM scratch`，内置 `ca-certificates`、二进制以及默认的
  `/etc/mech-notice/config.yaml`、`/etc/mech-notice/sarcasm.yaml`。
- `.github/workflows/docker.yml` 只负责构建 Docker 镜像；非 PR 事件会推送到 GHCR。
- Kubernetes 部署使用 kustomize（根目录 `kustomization.yaml`），没有 Service：
  `configMapGenerator` 会把根目录的 `config.yaml`、`sarcasm.yaml` 打包成 ConfigMap 挂到
  `/etc/mech-notice`。

```bash
# 按需创建命名空间，并在同一命名空间创建 token secret
kubectl create namespace mech
kubectl -n mech create secret generic mech-notice-bot \
  --from-literal=TELEGRAM_BOT_TOKEN='...'

# 如需固定命名空间，先取消 kustomization.yaml 中 # namespace: mech 的注释
kubectl apply -k .
```

部署固定为单副本且 `strategy: Recreate`，避免滚动更新期间两个 Pod 同时播报造成重复消息。

## 环境约束

- Telegram 发送走 T老湿 的 tgapi 转发：`api_base` 默认 `https://tgapi.wetofu.me`，**默认不挂代理**。
  需要挂代理时在配置里写 `telegram.proxy`（如 `socks5://host:port`）。
- Token 只从环境变量读取（默认 `TELEGRAM_BOT_TOKEN`），不落盘、不进日志。
- 进程是 gateway 的子进程，Hermes 重启会带走它 —— 用 `./run.sh start` 拉回来，或者靠 cron 看门狗 `2b2742e2eb04`（每 10 分钟）自动拉起。
