<a name="top"></a>

<p align="center">
  <img src=".github/banner.png" alt="GoShare" width="100%">
</p>

<p align="center">
  <strong>一个团队网关，每人一把 API 密钥，按成员和模型追踪用量。</strong><br>
  A self-hosted gateway for OpenCode Go with personal keys, model permissions and usage budgets.
</p>

<p align="center">
  <a href="#quick-start"><img alt="GoShare v0.2.0" src="https://img.shields.io/badge/GoShare-v0.2.0-3256ED?style=flat-square"></a>
  <a href="LICENSE"><img alt="MIT License" src="https://img.shields.io/badge/License-MIT-178451?style=flat-square"></a>
  <img alt="Go 1.27" src="https://img.shields.io/badge/Go-1.27-087EA4?style=flat-square&amp;logo=go&amp;logoColor=white">
  <img alt="Vue 3" src="https://img.shields.io/badge/Vue-3-19865C?style=flat-square&amp;logo=vuedotjs&amp;logoColor=white">
  <img alt="SQLite" src="https://img.shields.io/badge/SQLite-embedded-17527B?style=flat-square&amp;logo=sqlite&amp;logoColor=white">
  <a href="#deploy"><img alt="Docker Compose" src="https://img.shields.io/badge/Docker-Compose-176DE5?style=flat-square&amp;logo=docker&amp;logoColor=white"></a>
  <a href="#dev"><img alt="pnpm 10.20.0" src="https://img.shields.io/badge/pnpm-10.20.0-AD6617?style=flat-square&amp;logo=pnpm&amp;logoColor=white"></a>
</p>

<p align="center">
  <a href="#zh"><b>简体中文</b></a>　·　<a href="#en"><b>English</b></a>　·　<a href="#ja"><b>日本語</b></a>
</p>
<p align="center">
  <a href="#preview">界面预览</a>　·　<a href="#start">快速开始</a>　·　<a href="#api">API 接入</a>　·　<a href="#deploy">部署与备份</a>　·　<a href="#dev">源码开发</a>
</p>

<a name="preview"></a>

[![GoShare 总览 · Monthly usage, forecast, model rankings and recent requests](.github/overview.png)](.github/overview.png)

<table>
  <tr>
    <td width="40%" align="center" valign="top">
      <strong>成员分配 · Budget allocation</strong><br>
      <a href=".github/members.png"><img src=".github/members.png" alt="按 5∶3∶2 分配三位成员的月预算 · Weighted monthly budgets" width="100%"></a>
    </td>
    <td width="60%" align="center" valign="top">
      <strong>我的份额 · My allowance</strong><br>
      <a href=".github/share.png"><img src=".github/share.png" alt="个人剩余额度和团队限额 · Personal and team limits" width="100%"></a>
    </td>
  </tr>
  <tr>
    <td width="40%" align="center" valign="top">
      <strong>邀请审批 · Invitations</strong><br>
      <a href=".github/invite.png"><img src=".github/invite.png" alt="邀请链接和加入审批 · Review join requests" width="100%"></a>
    </td>
    <td width="60%" align="center" valign="top">
      <strong>模型规则 · Model access</strong><br>
      <a href=".github/rules.png"><img src=".github/rules.png" alt="设置团队默认规则与个人例外 · Team defaults and member overrides" width="100%"></a>
    </td>
  </tr>
</table>

<p align="center"><sub>截图使用示例数据，邀请链接仅供演示。点击图片可查看原图。<br>Demo data only · Select an image to enlarge · 画像をクリックすると拡大できます</sub></p>

---

<a name="zh"></a>

## 简体中文

GoShare 把 OpenCode Go 的上游密钥留在自托管网关。成员用各自的 `gs_…` 密钥连接客户端，车主可以审批成员、分配预算、限制模型，并按成员或模型核对用量。控制台、网关和 SQLite 集成在一个可执行文件中。

以截图里的三人车队为例，月预算 **50 美元**，权重为 **5∶3∶2**，三人分别分到 **25、15、10 美元**。第一位成员已用 16.12 美元，在「我的份额」就能看到还剩 8.88 美元。首页的 68% 则表示整个车队已用的官方月度额度。

<a name="start"></a>

### 快速开始

#### Docker Compose

下载并解压源码，在包含 `compose.yaml` 的目录执行以下命令。

```sh
docker compose up -d --build
curl -fsS http://127.0.0.1:8787/healthz
```

打开 [本机控制台](http://127.0.0.1:8787)。首页自带示例数据，无需绑定密钥就能浏览。停止服务用 `docker compose down`，数据保存在命名卷中。保留数据时请勿加 `-v`。

#### Windows 与 Linux

已有可执行文件时，Windows 运行 `.\goshare.exe`，Linux 运行 `chmod +x goshare-linux-amd64 && ./goshare-linux-amd64`。从源码构建请看[开发命令](#dev)。

### 从创建车队到第一次请求

1. **车主创建工作区**。注册后点击「创建车队」。邮箱仅用作登录名，密码长度为 10 至 72 字节。一个账号可以切换多个车队。
2. **绑定订阅**。在「订阅」填写有权使用的 Go 或 Go Plus 密钥。网关会校验用量，并发送简短的推理请求来识别方案，可能消耗少量额度。仅体验邀请和审批时可以跳过。
3. **邀请成员**。在「邀请」生成有效期为 7 天的链接。对方注册并申请，车主审批后加入。重新生成后旧链接立即失效。本机可用两个浏览器会话演练，跨设备请先[配置 HTTPS](#deploy)，再从团队域名生成链接。
4. **设置预算与模型**。「成员」支持平均分配、自定义权重和自由使用。「规则」可为全队指定允许的模型，个人规则优先。未设置时允许全部模型。
5. **成员创建密钥**。进入「API 密钥」创建个人密钥，在「接入指南」复制客户端配置。成员离队后该车队的个人密钥失效，已经转发的请求会继续执行。

<a name="api"></a>

### API 接入

OpenAI 兼容客户端的基础地址为 `http://127.0.0.1:8787/v1`。把**个人密钥**放入客户端环境变量 `GOSHARE_API_KEY`。OpenCode 用户可以直接复制「接入指南」中的配置。先获取模型 ID，再选一个与请求协议匹配且获准使用的模型。

```sh
curl -fsS http://127.0.0.1:8787/v1/models \
  -H "Authorization: Bearer $GOSHARE_API_KEY"
```

<details>
<summary><strong>发送 Chat Completions 流式请求</strong> · Streaming example · ストリーミング例</summary>

以下示例适用于 Bash。按提示粘贴模型 ID。执行后会发起一次真实推理。

```bash
read -r -p "Model ID: " MODEL
curl -N http://127.0.0.1:8787/v1/chat/completions \
  -H "Authorization: Bearer $GOSHARE_API_KEY" \
  -H "Content-Type: application/json" \
  -d "$(printf '{"model":"%s","stream":true,"messages":[{"role":"user","content":"Hello"}]}' "$MODEL")"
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

### 额度如何计算

| 窗口 | 个人预算占月度份额的比例 | 月度份额为 25 美元时 |
| --- | ---: | ---: |
| 5 小时 | 20% | 5.00 美元 |
| 每周 | 50% | 12.50 美元 |
| 每月 | 100% | 25.00 美元 |

预算为零或选择自由使用时，网关仍记录消耗。任一官方窗口用尽，网关暂停新推理。车主可在「订阅」手动同步，网关也会在推理前刷新过期或已超过 120 秒的快照。

> [!IMPORTANT]
> **本地预算是软上限。** 每次请求完成后才能结算，下一次请求前才校验预算。并发、长请求和快照延迟都可能导致超额。若需避免额外扣费，请在上游关闭额外用量付费。

<details>
<summary>计量口径、日志权限与异常排查</summary>

- **计量**按请求开始时间归入账期。以 `usage.opencode.allowance` 计入预算，按十亿分之一美元存储。`usage.opencode.list_cost` 表示模型标价，`usage.cost` 仅供内部记录。窗口起点由官方重置时间推算，短月和跨账期请求可能有偏差。
- **趋势**根据已记录快照展示，缺失日期不补值。预测按本期平均消耗外推。离队成员历史保留，站外用量不会自动分摊给现有成员。
- **请求**可按成员、状态、协议和时间筛选，支持 CSV 导出。车主可查看全队请求明细，普通成员仅看自己的明细和团队汇总。流式输出可记录首个 Token 耗时。错误统计仅覆盖已转发的请求，499 表示取消。
- **待核对**通常来自缺少用量回执、流中断或重启遗留请求。单个 SSE 事件或非流式响应超过 4 MiB 时，网关可能无法解析用量。
- **排查**遇到 `401` 先核对个人密钥，`403` 检查模型规则，`429` 查看返回信息、个人预算、官方窗口和请求频率。

</details>

<a name="deploy"></a>

### 部署与备份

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

### 源码开发

需要 Go 1.27、Node.js 24 和 pnpm 10.20.0。前端使用唯一锁文件 `pnpm-lock.yaml`。下面的命令在项目根目录运行。

```sh
pnpm install --frozen-lockfile
pnpm test
go vet ./...
```

`pnpm test` 依次完成类型检查、前端打包、Go 测试和 Vue 测试。`main.go` 在编译时嵌入 `dist/`，所以首次执行 `go build` 前要先运行 `pnpm run build`。

| 任务 | 命令 |
| --- | --- |
| 只测后端 | `go test ./server` |
| Windows 构建 | `pnpm run release` |
| 前端热更新 | 后端启动后在另一个终端运行 `pnpm dev` |
| 用量汇总基准测试 | `go test -bench=Console -benchmem ./server` |

Linux x64 构建命令（Bash）

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
  go build -trimpath -ldflags="-s -w" -o bin/goshare-linux-amd64 .
```

`server/` 包含网关、SQLite 表结构、迁移和 Go 测试。`web/` 包含 Vue 控制台和组件测试。`public/` 存放运行时静态资源。`.github/` 中的文档图片不会进入可执行文件。

[返回顶部](#top) · [English](#en) · [日本語](#ja)

---

<a name="en"></a>

## English

GoShare is a self-hosted API gateway for authorized OpenCode Go and Go Plus users. The owner keeps the upstream key on the server. Each member gets a personal key, an allowance and a set of permitted models. The Vue console, Go gateway and SQLite database engine ship in one executable.

[See the console](#preview) · [Quick start](#quick-start) · [API reference](#api) · [Build from source](#dev)

### Quick start

From the directory containing `compose.yaml`, run the following commands.

```sh
docker compose up -d --build
curl -fsS http://127.0.0.1:8787/healthz
```

Open [the local console](http://127.0.0.1:8787) to explore sample data without a key. The interface is in Simplified Chinese. The labels below match the buttons on screen.

1. Select **注册** to register, then **创建车队** to create a team. Email is a login name only. Use a password of 10–72 bytes.
2. In **订阅**, connect an authorized upstream key. Plan detection may make small inference requests. You can try invitations without connecting a plan.
3. Use **邀请** to issue a seven-day link and approve requests to join. Generating a new link invalidates the previous one. For remote members, generate links from your HTTPS domain.
4. In **成员**, split a monthly budget equally, assign weights or track usage without enforcing personal limits. In **规则**, set a team model allowlist or override it for a member.
5. Each member creates a key in **API 密钥** and copies the configuration from **接入指南**. Leaving a team invalidates that member’s keys for the team.

### Connect a client

Use `http://127.0.0.1:8787/v1` as the OpenAI-compatible base URL. Set `GOSHARE_API_KEY` to a **personal** key in your client environment. List the available models before sending a request.

```sh
curl -fsS http://127.0.0.1:8787/v1/models \
  -H "Authorization: Bearer $GOSHARE_API_KEY"
```

Use `POST /v1/chat/completions`, `POST /v1/responses` or `POST /v1/messages` with a model that supports that protocol. The gateway accepts Bearer authentication or `x-api-key`, uncompressed JSON up to 16 MiB, and JSON or SSE responses. The upstream timeout is 15 minutes. The gateway does not translate between protocols.

### Budgets and logs

The [example team](.github/members.png) splits a $50 budget using weights of 5, 3 and 2. The first member receives $25 per month, $12.50 per week and $5 per five-hour window. After using $16.12 the member has $8.88 left for the month. **我的份额** shows this balance alongside the upstream limits.

**Local budgets are soft limits.** GoShare checks the recorded allowance before each request. Concurrent requests may exceed a budget before the final usage arrives. Disable paid overages upstream if you need to avoid extra charges. An exhausted upstream window pauses new inference even if a member still has budget left.

The owner can inspect team requests. Members can view their own requests and team totals. Request and audit metadata are retained for 30 days. GoShare does not log prompts or model responses. A missing receipt or an interrupted stream may leave usage pending reconciliation.

### Run and maintain

- **Native builds.** Run `.\goshare.exe` on Windows or `chmod +x goshare-linux-amd64 && ./goshare-linux-amd64` on Linux. To build from source, install Go 1.27, Node.js 24 and pnpm 10.20.0. Run `pnpm install --frozen-lockfile`, `pnpm test` and `go vet ./...`, then use the [platform build commands](#dev).
- **Networking.** `GOSHARE_ADDR` defaults to `127.0.0.1:8787`. Set `GOSHARE_SECURE=1` behind HTTPS. Preserve `Host`, replace forwarded IP headers, rate-limit at the proxy and disable response buffering for SSE. Keep request bodies out of proxy logs.
- **Backups.** `GOSHARE_DATA` defaults to `data/` beside the executable. Compose mounts a named volume at `/data`. Stop the service before copying it. Restore the database and `master.key` together. Only one process should use a data directory. `docker compose down` stops the stack while keeping the volume.
- **Scope.** Use only with permission. Review the [upstream terms](https://opencode.ai/legal/terms-of-service) before serving third parties. The software license does not grant access to hosted services.

[Back to top](#top) · [简体中文](#zh) · [日本語](#ja)

---

<a name="ja"></a>

## 日本語

GoShare は、利用許可を得たチーム向けの OpenCode Go / Go Plus 用セルフホスト型 API ゲートウェイです。上流の API キーはサーバーで管理し、各メンバーは自分専用のキーを使います。管理画面、ゲートウェイ、SQLite は 1 つの実行ファイルにまとまっています。

[画面を見る](#preview) · [API 一覧](#api) · [ビルド手順](#dev)

### クイックスタート

ソースを展開し、`compose.yaml` があるディレクトリで実行します。

```sh
docker compose up -d --build
curl -fsS http://127.0.0.1:8787/healthz
```

[管理画面](http://127.0.0.1:8787)を開くと、キーを登録する前にサンプルデータを確認できます。画面は簡体字中国語です。以下の太字は実際のメニュー名です。

1. **注册** で登録し、**创建车队** でチームを作成します。メールアドレスはログイン名として使います。パスワードは 10～72 バイトです。
2. **订阅** で利用権限のあるキーを登録します。プランの判定時に短い推論リクエストを送信するため、少量の利用枠を消費することがあります。
3. **邀请** で有効期間 7 日間のリンクを発行し、参加申請を承認します。再発行すると古いリンクは無効になります。別の端末から参加する場合は、チーム用の HTTPS ドメインでリンクを発行してください。
4. **成员** で均等配分、重み付き配分、制限なしのいずれかを選びます。**规则** では個人のモデル設定がチームの既定値に優先します。
5. 各メンバーが **API 密钥** で個人キーを発行し、**接入指南** からクライアント設定をコピーします。チームを退出すると、そのチームの個人キーは無効になります。

### API の接続

OpenAI 互換クライアントのベース URL は `http://127.0.0.1:8787/v1` です。環境変数 `GOSHARE_API_KEY` に個人キーを設定してから、モデル一覧を取得します。

```sh
curl -fsS http://127.0.0.1:8787/v1/models \
  -H "Authorization: Bearer $GOSHARE_API_KEY"
```

推論には `POST /v1/chat/completions`、`POST /v1/responses`、`POST /v1/messages` を使えます。各形式に対応するモデルを選んでください。認証には Bearer または `x-api-key` を使用します。リクエストは最大 16 MiB の非圧縮 JSON、応答は JSON または SSE です。上流のタイムアウトは 15 分です。

### 利用枠と履歴

[画面の例](.github/members.png)では、月額 50 ドルの予算を 5 対 3 対 2 で配分しています。最初のメンバーの予算は月 25 ドル、週 12.50 ドル、5 時間あたり 5 ドルです。16.12 ドル使った時点での月間残額は 8.88 ドルです。**我的份额** で個人の残額とチーム全体の利用状況を確認できます。

**ローカル予算は目安です。** 消費量はリクエスト完了後に確定し、次のリクエストの前に判定します。同時実行で予算を超えることがあります。追加課金を避けるには、上流サービスで超過分の課金を無効にしてください。上流の利用枠を使い切ると、新たな推論は停止します。

オーナーはチーム全員のリクエスト詳細を、一般メンバーは自分の詳細とチームの集計を確認できます。リクエストと監査の記録は 30 日間保持します。プロンプトと回答の本文はログに保存しません。

### ビルドと運用

- **ビルド**。Go 1.27、Node.js 24、pnpm 10.20.0 を用意し、`pnpm install --frozen-lockfile`、`pnpm test`、`go vet ./...` の順に実行します。[OS 別のコマンド](#dev)でビルドし、Windows では `.\goshare.exe`、Linux では `./goshare-linux-amd64` を起動します。
- **ネットワーク**。`GOSHARE_ADDR` の既定値は `127.0.0.1:8787` です。HTTPS では `GOSHARE_SECURE=1` を設定します。プロキシで `Host` を保持し、転送元 IP ヘッダーを上書きします。SSE のバッファリングとリクエスト本文の記録を無効にしてください。
- **バックアップ**。`GOSHARE_DATA` の既定値は実行ファイルと同じ場所の `data/` です。Compose では `/data` に名前付きボリュームをマウントします。停止後にディレクトリ全体をバックアップし、データベースと `master.key` を必ずセットで復元してください。同じディレクトリを複数のプロセスで共有しないでください。
- **利用範囲**。第三者にサービスを提供する前に、[上流の利用規約](https://opencode.ai/legal/terms-of-service)と必要な許可を確認してください。

[先頭へ戻る](#top) · [简体中文](#zh) · [English](#en)

---

## License · 许可 · ライセンス

GoShare 原创代码采用 [MIT](LICENSE) 许可。字体、第三方依赖和品牌标识保留各自的许可与权利，详见[第三方声明](THIRD_PARTY_NOTICES.txt)。

GoShare code is licensed under [MIT](LICENSE). Fonts and third-party assets retain their own terms. All trademarks belong to their respective owners. GoShare is independent of OpenCode.

GoShare のコードは [MIT](LICENSE) ライセンスです。フォント、外部素材、商標にはそれぞれの条件が適用されます。

**参考与致谢 · Credits**　[OpenCode Go](https://opencode.ai/docs/console/go/) · [Inference API](https://opencode.ai/docs/console/api/inference/) · [Gateways](https://opencode.ai/docs/console/gateways/) · [ikik-api](https://github.com/wenyi401/ikik-api) · [OpenCodeGO-Router](https://github.com/JohnGrubba/OpenCodeGO-Router)
