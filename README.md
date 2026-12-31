<a name="top"></a>

<p align="center">
  <img src="docs/screenshots/banner.png" alt="GoShare" width="100%">
</p>

<p align="center">
  <strong>面向 OpenCode Go 和 Go Plus 的自托管团队网关</strong>
</p>

<p align="center">
  <strong>简体中文</strong>　·　<a href="docs/README.en.md">English</a>　·　<a href="docs/README.ja.md">日本語</a>
</p>

<p align="center">
  <a href="#start"><img alt="GoShare v0.2.0" src="https://img.shields.io/badge/GoShare-v0.2.0-3256ED?style=flat-square"></a>
  <a href="LICENSE"><img alt="MIT 许可" src="https://img.shields.io/badge/License-MIT-178451?style=flat-square"></a>
  <img alt="Go 1.27" src="https://img.shields.io/badge/Go-1.27-087EA4?style=flat-square&amp;logo=go&amp;logoColor=white">
  <img alt="Vue 3" src="https://img.shields.io/badge/Vue-3-19865C?style=flat-square&amp;logo=vuedotjs&amp;logoColor=white">
  <img alt="SQLite" src="https://img.shields.io/badge/SQLite-embedded-17527B?style=flat-square&amp;logo=sqlite&amp;logoColor=white">
  <a href="#deploy"><img alt="Docker Compose" src="https://img.shields.io/badge/Docker-Compose-176DE5?style=flat-square&amp;logo=docker&amp;logoColor=white"></a>
  <a href="#dev"><img alt="pnpm 10.20.0" src="https://img.shields.io/badge/pnpm-10.20.0-AD6617?style=flat-square&amp;logo=pnpm&amp;logoColor=white"></a>
</p>

<p align="center">
  <a href="#preview">界面预览</a> · <a href="#start">快速开始</a> · <a href="#api">API 接入</a> · <a href="#limits">额度计算</a> · <a href="#deploy">部署与备份</a> · <a href="#dev">源码开发</a>
</p>

GoShare 把上游密钥保存在服务器上。成员用各自的 `gs_…` 密钥接入客户端，车主可以按人分配预算、指定可用模型，并按成员或模型核对用量。一个可执行文件就包含了 Vue 控制台、Go 网关和 SQLite 数据库引擎。

<a name="preview"></a>

## 界面预览

截图使用示例数据，邀请链接仅供演示。点击任意截图可查看原图。

### 车队总览

首页显示车队已用的官方月度额度，并根据本期用量预测账期结束时的使用比例。右侧列出最近的请求和审计记录。

[![车队已用月度额度的 68%，预计本期结束时将用到 85%](docs/screenshots/overview.png)](docs/screenshots/overview.png)

### 成员与预算分配

车队每月的本地预算为 **50 美元**。按 **5∶3∶2** 分配后，三位成员分别获得 **25、15、10 美元**。图表可以对比每个人的累计消耗。

[![三位成员的用量曲线、预算权重和各自的月度份额](docs/screenshots/members.png)](docs/screenshots/members.png)

### 我的份额

第一位成员已用 16.12 美元，还剩 **8.88 美元**。左侧显示个人预算，右侧显示全队共享的官方额度。

[![个人的 5 小时、每周和每月用量，以及全队的额度使用率](docs/screenshots/share.png)](docs/screenshots/share.png)

### 邀请与审批

车主可以复制或撤销邀请链接，并逐一审批入队申请。

[![有效期为 7 天的邀请链接和一条待审批的入队申请](docs/screenshots/invite.png)](docs/screenshots/invite.png)

### 模型规则

车队默认允许使用全部模型。为某位成员单独设置规则后，该成员只能使用指定的模型。

[![车队允许全部模型，Mika 可以使用其中两款](docs/screenshots/rules.png)](docs/screenshots/rules.png)

<a name="start"></a>

## 快速开始

### Docker Compose

克隆仓库后在仓库根目录启动服务；如果已经下载源码，直接从第三行开始执行。

```sh
git clone https://github.com/hzw190/GoShare.git
cd GoShare
docker compose -f deploy/compose.yaml up -d --build
curl -fsS http://127.0.0.1:8787/healthz
```

打开[本机控制台](http://127.0.0.1:8787)。首页自带示例数据，无需绑定密钥就能浏览。停止服务用 `docker compose -f deploy/compose.yaml down`，数据保存在命名卷中。保留数据时请勿加 `-v`。

### Windows 与 Linux

已有可执行文件时，Windows 运行 `.\goshare.exe`，Linux 运行 `chmod +x goshare-linux-amd64 && ./goshare-linux-amd64`。从源码构建请看[开发命令](#dev)。

### 团队设置

1. **创建车队**。注册后点击「创建车队」。邮箱仅用作登录名，密码长度为 10 至 72 字节。一个账号可以切换多个车队。
2. **绑定订阅**。在「订阅」填写有权使用的 Go 或 Go Plus 密钥。网关会校验用量，并发送简短的推理请求来识别方案，可能消耗少量额度。仅体验邀请和审批时可以跳过。
3. **邀请成员**。在「邀请」生成有效期为 7 天的链接。对方注册并申请，车主审批后加入。重新生成后旧链接立即失效。本机可用两个浏览器会话演练，跨设备请先[配置 HTTPS](#deploy)，再从团队域名生成链接。
4. **设置预算与模型**。「成员」支持平均分配、自定义权重和自由使用。「规则」可为全队指定允许的模型，个人规则优先。未设置时允许全部模型。
5. **成员创建密钥**。进入「API 密钥」创建个人密钥，在「接入指南」复制客户端配置。成员离队后该车队的个人密钥失效，已经转发的请求会继续执行。

<a name="api"></a>

## API 接入

OpenAI 兼容客户端的基础地址为 `http://127.0.0.1:8787/v1`。把**个人密钥**放入客户端环境变量 `GOSHARE_API_KEY`。OpenCode 用户可以直接复制「接入指南」中的配置。先用下面的命令获取模型 ID，再选一个与请求协议匹配且获准使用的模型。

```sh
curl -fsS http://127.0.0.1:8787/v1/models \
  -H "Authorization: Bearer $GOSHARE_API_KEY"
```

<details>
<summary><strong>发送 Chat Completions 流式请求</strong></summary>

在 Bash 中运行以下命令，按提示粘贴模型 ID。请求会实际消耗额度。

```bash
read -r -p "请输入模型 ID " MODEL
curl -N http://127.0.0.1:8787/v1/chat/completions \
  -H "Authorization: Bearer $GOSHARE_API_KEY" \
  -H "Content-Type: application/json" \
  -d "$(printf '{"model":"%s","stream":true,"messages":[{"role":"user","content":"你好"}]}' "$MODEL")"
```

</details>

<details>
<summary><strong>Windows PowerShell 查询模型列表</strong></summary>

```powershell
$headers = @{ Authorization = "Bearer $env:GOSHARE_API_KEY" }
Invoke-RestMethod -Uri "http://127.0.0.1:8787/v1/models" -Headers $headers
```

</details>

| 接口 | 方法与本地路径 |
| --- | --- |
| 模型目录 | `GET /v1/models` |
| Chat Completions | `POST /v1/chat/completions` |
| Responses | `POST /v1/responses` |
| Messages | `POST /v1/messages` |

<details>
<summary>上游路由映射</summary>

所有推理请求均发往 `opencode.ai`，下表左侧为网关路径，右侧为上游路径。

```text
/v1/models             /inference/go/v1/models
/v1/chat/completions   /inference/go/openai/v1/chat/completions
/v1/responses          /inference/go/openai/v1/responses
/v1/messages           /inference/go/anthropic/v1/messages
```

</details>

也可用 `x-api-key` 传递个人密钥。支持 JSON 和 SSE，网关自动关联会话。请求体须为未压缩 JSON，最大 16 MiB，上游超时 15 分钟。暂不支持协议转换、WebSocket、图像、音频和 Gemini 原生接口。

<a name="limits"></a>

## 额度如何计算

| 窗口 | 个人预算占月度份额的比例 | 月度份额为 25 美元时 |
| --- | ---: | ---: |
| 5 小时 | 20% | 5.00 美元 |
| 每周 | 50% | 12.50 美元 |
| 每月 | 100% | 25.00 美元 |

月预算设为零或选择自由使用时，网关仍记录消耗。任一官方窗口用尽，网关暂停新推理。车主可在「订阅」手动同步，网关也会在推理前刷新过期或已超过 120 秒的快照。

> [!IMPORTANT]
> **本地预算是软上限。** 每次请求完成后才能结算，下一次请求前才校验预算。并发、长请求和快照延迟都可能导致超额。若需避免额外扣费，请在上游关闭额外用量付费。

<details>
<summary>计量口径、日志权限与异常排查</summary>

- **计量**按请求开始时间归入账期。以 `usage.opencode.allowance` 计入预算，并按其 Go 月度额度比例归一化到订阅价格口径（Go 月度 10 美元，即上游 allowance ÷ 6），按十亿分之一美元存储。`usage.opencode.list_cost` 表示模型标价，`usage.cost` 仅供内部记录。窗口起点由官方重置时间推算，短月和跨账期请求可能有偏差。
- **趋势**根据已记录快照展示，缺失日期不补值。预测按本期平均消耗外推。离队成员历史保留，站外用量不会自动分摊给现有成员。
- **请求**可按成员、状态、协议和时间筛选，支持 CSV 导出。车主可查看全队请求明细，普通成员仅看自己的明细和团队汇总。流式输出可记录首个 Token 耗时。错误统计仅覆盖已转发的请求，499 表示取消。
- **待核对**通常来自缺少用量回执、流中断或重启遗留请求。单个 SSE 事件或非流式响应超过 4 MiB 时，网关可能无法解析用量。
- **排查**遇到 `401` 先核对个人密钥，`403` 检查模型规则，`429` 查看返回信息、个人预算、官方窗口和请求频率。

</details>

<a name="deploy"></a>

## 部署与备份

| 环境变量 | 默认值 | 用途 |
| --- | --- | --- |
| `GOSHARE_ADDR` | `127.0.0.1:8787` | 程序监听地址。Compose 仅向宿主机回环地址发布端口 |
| `GOSHARE_DATA` | 可执行文件旁的 `data/` | 存放 SQLite、WAL 和 `master.key`。容器内为 `/data` |
| `GOSHARE_SECURE` | `0` | 使用 HTTPS 时设为 `1`，启用 Secure Cookie |

- **团队访问**。通过受控的 HTTPS 反向代理提供服务，保留 `Host`，覆盖 `X-Real-IP` 和 `X-Forwarded-For`，关闭 SSE 缓冲和请求体日志。为长请求配置足够的超时，并在入口按客户端 IP 限流。登录与注册共用每分钟 25 次的 IP 限制。
- **数据保护**。密码使用 bcrypt，会话仅存摘要。个人密钥、邀请令牌和上游密钥有 AES-256-GCM 加密副本。请求和审计日志保留 30 天。网关会处理请求内容，应用日志不保存提示词与回答正文。导出的 CSV 可能含成员信息。
- **升级与恢复**。每个数据目录只运行一个实例。升级前停服，完整备份数据目录或命名卷，异地加密保存。恢复时一并还原数据库和对应的 `master.key`。泄露整份备份可能暴露凭证，丢失主密钥将无法解密旧凭证。
- **使用范围**。适合自用及已获授权的团队。当前没有邮箱验证、密码找回或多节点协调。向第三方提供服务前，请核对 [OpenCode 服务条款](https://opencode.ai/legal/terms-of-service)并取得所需的书面授权。Go Teams 的独立席位应按成员分别处理。

<a name="dev"></a>

## 源码开发

需要 Go 1.27、Node.js 24 和 pnpm 10.20.0。前端源码与唯一锁文件 `pnpm-lock.yaml` 都在 `web/`。在项目根目录运行：

```sh
pnpm --dir web install --frozen-lockfile
pnpm --dir web test
go vet ./...
```

`pnpm --dir web test` 依次完成类型检查、前端打包、Go 测试和 Vue 测试。`main.go` 在编译时嵌入 `dist/`，所以首次执行 `go build` 前要先运行 `pnpm --dir web run build`。

| 任务 | 命令 |
| --- | --- |
| 只测后端 | `go test ./server` |
| Windows 构建 | `pnpm --dir web run release` |
| 前端热更新 | 后端启动后在另一个终端运行 `pnpm --dir web dev` |
| 用量汇总基准测试 | `go test -bench=Console -benchmem ./server` |

Linux x64 构建命令（Bash）

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
  go build -trimpath -ldflags="-s -w" -o bin/goshare-linux-amd64 .
```

`server/` 包含网关、SQLite 表结构、迁移和 Go 测试。`web/` 包含 Vue 控制台、组件测试、`package.json`、`pnpm-lock.yaml` 与静态资源 `public/`。`docs/` 存放多语言说明、第三方声明和文档截图；`deploy/` 存放 Docker 配置。

## 许可与致谢

GoShare 是独立项目，与 OpenCode 无隶属关系。原创代码采用 [MIT 许可](LICENSE)。字体、第三方依赖和品牌标识保留各自的许可与权利，详见[第三方声明](docs/THIRD_PARTY_NOTICES.txt)。

**参考与致谢**　[OpenCode Go](https://opencode.ai/docs/console/go/) · [推理 API](https://opencode.ai/docs/console/api/inference/) · [网关](https://opencode.ai/docs/console/gateways/) · [ikik-api](https://github.com/wenyi401/ikik-api) · [OpenCodeGO-Router](https://github.com/JohnGrubba/OpenCodeGO-Router)

[返回顶部](#top)
