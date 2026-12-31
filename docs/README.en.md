<a name="top"></a>

<p align="center">
  <img src="screenshots/banner.png" alt="GoShare" width="100%">
</p>

<p align="center">
  <strong>A self-hosted team gateway for OpenCode Go and Go Plus</strong>
</p>

<p align="center">
  <a href="../README.md">简体中文</a>　·　<strong>English</strong>　·　<a href="README.ja.md">日本語</a>
</p>

<p align="center">
  <a href="#start"><img alt="GoShare v0.2.0" src="https://img.shields.io/badge/GoShare-v0.2.0-3256ED?style=flat-square"></a>
  <a href="LICENSE"><img alt="MIT License" src="https://img.shields.io/badge/License-MIT-178451?style=flat-square"></a>
  <img alt="Go 1.27" src="https://img.shields.io/badge/Go-1.27-087EA4?style=flat-square&amp;logo=go&amp;logoColor=white">
  <img alt="Vue 3" src="https://img.shields.io/badge/Vue-3-19865C?style=flat-square&amp;logo=vuedotjs&amp;logoColor=white">
  <img alt="SQLite" src="https://img.shields.io/badge/SQLite-embedded-17527B?style=flat-square&amp;logo=sqlite&amp;logoColor=white">
  <a href="#deploy"><img alt="Docker Compose" src="https://img.shields.io/badge/Docker-Compose-176DE5?style=flat-square&amp;logo=docker&amp;logoColor=white"></a>
  <a href="#dev"><img alt="pnpm 10.20.0" src="https://img.shields.io/badge/pnpm-10.20.0-AD6617?style=flat-square&amp;logo=pnpm&amp;logoColor=white"></a>
</p>

<p align="center">
  <a href="#preview">Screenshots</a> · <a href="#start">Quick start</a> · <a href="#api">API guide</a> · <a href="#limits">Budgets</a> · <a href="#deploy">Deployment</a> · <a href="#dev">Development</a>
</p>

GoShare keeps the upstream key on your server. Each member connects with a personal `gs_…` key. The owner can allocate budgets, control model access and review usage by member or model. The Vue console, Go gateway and SQLite database engine ship in one executable.

<a name="preview"></a>

## Screenshots

The console is in Simplified Chinese. All data and the invitation link are examples. Select any screenshot to view it at full size.

### Team overview

Compare current usage with the forecast for the end of the billing cycle. Recent requests and changes to team settings appear on the right.

[![The team has used 68% of its monthly allowance, with 85% projected by the end of the cycle](screenshots/overview.en.png)](screenshots/overview.en.png)

### Member budgets

Split a **50 USD** monthly budget three ways. With weights of **5, 3 and 2**, the members receive **25, 15 and 10 USD** respectively. The chart compares their cumulative usage.

[![Usage curves and monthly allocations for three team members](screenshots/members.en.png)](screenshots/members.en.png)

### Personal allowance

The first member has spent 16.12 USD and has **8.88 USD** left this month. The left panel tracks personal budgets. The right panel shows the shared plan limits.

[![Personal five-hour, weekly and monthly usage alongside team usage](screenshots/share.en.png)](screenshots/share.en.png)

### Invitations and approvals

The owner can copy or revoke the invitation link and review each request to join.

[![A seven-day invitation link and one pending membership request](screenshots/invite.en.v2.png)](screenshots/invite.en.v2.png)

### Model access

The team can use all models by default. An individual rule can restrict a member to a specific set of models.

[![Mika can use two models while the rest of the team can use all models](screenshots/rules.en.png)](screenshots/rules.en.png)

<a name="start"></a>

## Quick start

### Docker Compose

Clone the repository and run these commands from the repository root. If you already have the source, start from the third command.

```sh
git clone https://github.com/hzw190/GoShare.git
cd GoShare
docker compose -f deploy/compose.yaml up -d --build
curl -fsS http://127.0.0.1:8787/healthz
```

Open the [local console](http://127.0.0.1:8787) to explore the sample data without a key. To stop the service and keep the named data volume, run `docker compose -f deploy/compose.yaml down` without `-v`.

### Windows and Linux

If you already have a binary, run `.\goshare.exe` on Windows or `chmod +x goshare-linux-amd64 && ./goshare-linux-amd64` on Linux. You can also [build from source](#dev).

### Set up a team

1. **Create a team** after registering. Your email address serves as your login name. Use a password of 10–72 bytes. You can switch between multiple teams with one account.
2. **Connect a subscription** using an authorized Go or Go Plus key. GoShare checks usage and sends a short inference request to identify the plan. This can consume a small amount of your allowance. You can skip this step to try invitations and approvals.
3. **Invite members** with a link that expires in seven days. Each member registers and applies to join, then the owner approves the request. Generating a new link invalidates the previous one. Test locally with two browser sessions. For other devices, [configure HTTPS](#deploy) first and generate the link on your team domain.
4. **Set budgets and model access.** Split the budget evenly, assign weights or track usage without personal limits. All models are available by default. An individual rule takes precedence over the team’s model list.
5. **Create personal API keys.** Each member creates a key and copies the client configuration from the setup guide. When a member leaves, their keys for that team stop working. Requests already forwarded continue to run.

<a name="api"></a>

## API guide

Set the base URL of your OpenAI-compatible client to `http://127.0.0.1:8787/v1`. Store your **personal key** in the client’s `GOSHARE_API_KEY` environment variable. OpenCode users can copy the configuration from the console’s setup guide. List the models, then choose an allowed model that supports your request format.

```sh
curl -fsS http://127.0.0.1:8787/v1/models \
  -H "Authorization: Bearer $GOSHARE_API_KEY"
```

<details>
<summary><strong>Stream a Chat Completions response</strong></summary>

Run this example in Bash and enter a model ID when prompted. This sends a live request and consumes allowance.

```bash
read -r -p "Model ID: " MODEL
curl -N http://127.0.0.1:8787/v1/chat/completions \
  -H "Authorization: Bearer $GOSHARE_API_KEY" \
  -H "Content-Type: application/json" \
  -d "$(printf '{"model":"%s","stream":true,"messages":[{"role":"user","content":"Hello"}]}' "$MODEL")"
```

</details>

<details>
<summary><strong>List models in Windows PowerShell</strong></summary>

```powershell
$headers = @{ Authorization = "Bearer $env:GOSHARE_API_KEY" }
Invoke-RestMethod -Uri "http://127.0.0.1:8787/v1/models" -Headers $headers
```

</details>

| Operation | Method and local path |
| --- | --- |
| List models | `GET /v1/models` |
| Chat Completions | `POST /v1/chat/completions` |
| Responses | `POST /v1/responses` |
| Messages | `POST /v1/messages` |

<details>
<summary>Upstream routes</summary>

GoShare forwards each local route on the left to the corresponding path on `opencode.ai` on the right.

```text
/v1/models             /inference/go/v1/models
/v1/chat/completions   /inference/go/openai/v1/chat/completions
/v1/responses          /inference/go/openai/v1/responses
/v1/messages           /inference/go/anthropic/v1/messages
```

</details>

You can also pass your personal key in the `x-api-key` header. GoShare associates requests with sessions automatically and supports JSON and SSE responses. Requests must use uncompressed JSON up to 16 MiB. The upstream timeout is 15 minutes. Protocol translation, WebSocket, image and audio endpoints, and the native Gemini API are currently unsupported.

<a name="limits"></a>

## How budgets work

| Window | Share of the monthly budget | Example for 25 USD per month |
| --- | ---: | ---: |
| 5 hours | 20% | 5.00 USD |
| Weekly | 50% | 12.50 USD |
| Monthly | 100% | 25.00 USD |

GoShare still records usage when the monthly budget is zero or personal limits are disabled. If any upstream allowance runs out, GoShare pauses new inference requests. The owner can sync usage manually in the subscription settings. Before inference, the gateway refreshes snapshots that have expired or are more than 120 seconds old.

> [!IMPORTANT]
> **Local budgets are soft limits.** GoShare records usage when a request finishes and checks the budget before the next request. Concurrent requests, long responses or delayed snapshots can lead to overruns. To avoid extra charges, disable paid overages with the upstream provider.

<details>
<summary>Accounting, log access and troubleshooting</summary>

- **Accounting.** The request start time determines its billing period. GoShare charges the budget using `usage.opencode.allowance`, normalized to the subscription-price basis (Go monthly $10, i.e. upstream allowance ÷ 6) and stored in billionths of a US dollar. `usage.opencode.list_cost` is the model’s list price. `usage.cost` is for internal records. Window start times are estimated from upstream reset times and may differ in short months or when requests span billing periods.
- **Trends.** Charts show recorded snapshots and leave missing dates blank. Forecasts use average consumption in the current cycle. GoShare retains the history of former members and does not distribute usage outside the gateway among current members.
- **Requests.** Filter by member, status, protocol or time, and export to CSV. Owners can inspect all team requests. Members can see their own request details and team totals. Streaming requests can include time to first token. Error statistics cover forwarded requests only. Status `499` indicates cancellation.
- **Pending usage.** Missing usage receipts, interrupted streams or a server restart can leave requests pending review. GoShare may be unable to read usage from an individual SSE event or a non-streaming response larger than 4 MiB.
- **Troubleshooting.** For `401`, check your personal key. For `403`, check the model rules. For `429`, read the response and check personal budgets, upstream limits and request frequency.

</details>

<a name="deploy"></a>

## Deployment and backups

| Variable | Default | Purpose |
| --- | --- | --- |
| `GOSHARE_ADDR` | `127.0.0.1:8787` | Listen address. Compose publishes the port only on the host’s loopback interface. |
| `GOSHARE_DATA` | `data/` beside the executable | Stores SQLite, its write-ahead log and `master.key`. The container uses `/data`. |
| `GOSHARE_SECURE` | `0` | Set to `1` when using HTTPS to enable secure cookies. |

- **Team access.** Use a trusted HTTPS reverse proxy. Preserve `Host`, overwrite `X-Real-IP` and `X-Forwarded-For`, and disable SSE buffering and request body logging. Allow time for long responses and rate-limit by client IP at the proxy. Registration and login share a limit of 25 requests per minute per IP.
- **Data protection.** GoShare hashes passwords with bcrypt and stores only session digests. It keeps AES-256-GCM encrypted copies of personal keys, invitation tokens and upstream keys. Request and audit logs are retained for 30 days. The gateway processes prompts and responses but omits their bodies from application logs. Exported CSV files may contain member information.
- **Upgrades and recovery.** Run one instance per data directory. Stop the service before upgrading and back up the entire data directory or named volume. Keep an encrypted copy off-site. Restore the database and its matching `master.key` together. Anyone with the full backup may be able to recover credentials. Losing the master key makes old credentials unreadable.
- **Permitted use.** Use GoShare for personal use or with an authorized team. Email verification, password recovery and multi-node coordination are currently unavailable. Before serving third parties, review the [OpenCode terms](https://opencode.ai/legal/terms-of-service) and obtain any required written permission. Manage Go Teams seats individually.

<a name="dev"></a>

## Development

Install Go 1.27, Node.js 24 and pnpm 10.20.0. Frontend source and the single lockfile `pnpm-lock.yaml` live in `web/`. Run these commands from the project root.

```sh
pnpm --dir web install --frozen-lockfile
pnpm --dir web test
go vet ./...
```

`pnpm --dir web test` checks types, builds the frontend, then runs the Go and Vue tests. Since `main.go` embeds `dist/` at compile time, run `pnpm --dir web run build` before your first standalone `go build`.

| Task | Command |
| --- | --- |
| Test the backend only | `go test ./server` |
| Build for Windows | `pnpm --dir web run release` |
| Start frontend hot reload | Start the backend, then run `pnpm --dir web dev` in a second terminal |
| Benchmark usage aggregation | `go test -bench=Console -benchmem ./server` |

Build for Linux x64 in Bash.

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
  go build -trimpath -ldflags="-s -w" -o bin/goshare-linux-amd64 .
```

`server/` contains the gateway, SQLite schema, migrations and Go tests. `web/` contains the Vue console, component tests, `package.json`, `pnpm-lock.yaml` and static assets in `public/`. `docs/` holds translated guides, third-party notices and documentation screenshots; `deploy/` holds the Docker configuration.

## License and credits

GoShare is independent of OpenCode. The code is licensed under [MIT](../LICENSE). Fonts, third-party dependencies and trademarks retain their respective rights and licenses. See the [third-party notices](THIRD_PARTY_NOTICES.txt).

**References and credits**　[OpenCode Go](https://opencode.ai/docs/console/go/) · [Inference API](https://opencode.ai/docs/console/api/inference/) · [Gateways](https://opencode.ai/docs/console/gateways/) · [ikik-api](https://github.com/wenyi401/ikik-api) · [OpenCodeGO-Router](https://github.com/JohnGrubba/OpenCodeGO-Router)

[Back to top](#top)
