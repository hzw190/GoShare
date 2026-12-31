<a name="top"></a>

<p align="center">
  <img src="screenshots/banner.png" alt="GoShare" width="100%">
</p>

<p align="center">
  <strong>OpenCode Go / Go Plus 向けのセルフホスト型チームゲートウェイ</strong>
</p>

<p align="center">
  <a href="../README.md">简体中文</a>　·　<a href="README.en.md">English</a>　·　<strong>日本語</strong>
</p>

<p align="center">
  <a href="#start"><img alt="GoShare v0.2.0" src="https://img.shields.io/badge/GoShare-v0.2.0-3256ED?style=flat-square"></a>
  <a href="LICENSE"><img alt="MIT ライセンス" src="https://img.shields.io/badge/License-MIT-178451?style=flat-square"></a>
  <img alt="Go 1.27" src="https://img.shields.io/badge/Go-1.27-087EA4?style=flat-square&amp;logo=go&amp;logoColor=white">
  <img alt="Vue 3" src="https://img.shields.io/badge/Vue-3-19865C?style=flat-square&amp;logo=vuedotjs&amp;logoColor=white">
  <img alt="SQLite" src="https://img.shields.io/badge/SQLite-embedded-17527B?style=flat-square&amp;logo=sqlite&amp;logoColor=white">
  <a href="#deploy"><img alt="Docker Compose" src="https://img.shields.io/badge/Docker-Compose-176DE5?style=flat-square&amp;logo=docker&amp;logoColor=white"></a>
  <a href="#dev"><img alt="pnpm 10.20.0" src="https://img.shields.io/badge/pnpm-10.20.0-AD6617?style=flat-square&amp;logo=pnpm&amp;logoColor=white"></a>
</p>

<p align="center">
  <a href="#preview">画面紹介</a> · <a href="#start">クイックスタート</a> · <a href="#api">API 接続</a> · <a href="#limits">予算の計算</a> · <a href="#deploy">運用とバックアップ</a> · <a href="#dev">開発手順</a>
</p>

GoShare は上流サービスの API キーをサーバーで管理します。各メンバーは専用の `gs_…` キーで接続します。オーナーは予算と利用できるモデルを個別に設定し、メンバー別・モデル別に利用状況を確認できます。Vue の管理画面、Go のゲートウェイ、SQLite を 1 つの実行ファイルにまとめています。

<a name="preview"></a>

## 画面紹介

管理画面は簡体字中国語です。表示データと招待リンクはサンプルです。各画像をクリックすると原寸で表示できます。

### チームの利用状況

今月の利用率と、請求期間の終了時点での予測値を比較できます。右側には直近のリクエストと設定の変更履歴が並びます。

[![チームの月間利用率は現在 68% で、今期末の予測は 85%](screenshots/overview.png)](screenshots/overview.png)

### メンバー別の予算配分

月額 **50 ドル** の予算を **5 対 3 対 2** で配分すると、3 人の予算はそれぞれ **25 ドル、15 ドル、10 ドル** になります。グラフで各メンバーの累計利用額を比較できます。

[![3 人の累計利用額の推移と、重みに応じた月間予算の内訳](screenshots/members.png)](screenshots/members.png)

### 個人の利用枠

最初のメンバーは今月すでに 16.12 ドルを使い、残りは **8.88 ドル** です。左側で個人の予算を、右側でチーム共通の利用枠を確認できます。

[![個人の 5 時間ごと、週ごと、月ごとの利用状況とチーム全体の利用枠](screenshots/share.png)](screenshots/share.png)

### 招待と参加申請

オーナーは招待リンクをコピーしたり無効にしたりできます。参加申請は 1 件ずつ確認して承認します。

[![有効期間が 7 日間の招待リンクと承認待ちの参加申請 1 件](screenshots/invite.png)](screenshots/invite.png)

### モデルの利用権限

初期設定では全員がすべてのモデルを使えます。個別のルールを設定すると、特定のメンバーが使えるモデルを限定できます。

[![Mika は 2 つのモデルを利用でき、ほかのメンバーには制限がない設定](screenshots/rules.png)](screenshots/rules.png)

<a name="start"></a>

## クイックスタート

### Docker Compose

リポジトリをクローンし、リポジトリのルートで次のコマンドを実行します。すでにソースを入手している場合は 3 行目から実行してください。

```sh
git clone https://github.com/hzw190/GoShare.git
cd GoShare
docker compose -f deploy/compose.yaml up -d --build
curl -fsS http://127.0.0.1:8787/healthz
```

[ローカルの管理画面](http://127.0.0.1:8787)を開くと、キーを登録する前にサンプルデータを確認できます。データを名前付きボリュームに残したまま停止するには、`-v` を付けずに `docker compose -f deploy/compose.yaml down` を実行してください。

### Windows と Linux

ビルド済みの実行ファイルがある場合は、Windows では `.\goshare.exe`、Linux では `chmod +x goshare-linux-amd64 && ./goshare-linux-amd64` を実行します。[ソースからビルドする手順](#dev)も参照できます。

### チームの設定

1. **チームを作成します。** アカウントの登録後にチームを作成してください。メールアドレスはログイン名としてのみ使用します。パスワードは 10～72 バイトです。1 つのアカウントで複数のチームを切り替えられます。
2. **サブスクリプションを連携します。** 利用権限のある Go または Go Plus のキーを登録します。GoShare は利用状況を確認し、プランを判定するために短い推論リクエストを送信します。少量の利用枠を消費することがあります。招待と承認だけを試す場合は、この手順を省略できます。
3. **メンバーを招待します。** 有効期間が 7 日間のリンクを発行します。招待された人が登録して参加を申請し、オーナーが承認します。再発行すると以前のリンクは無効になります。ローカルではブラウザーのセッションを 2 つ使って試せます。別の端末から参加する場合は、先に [HTTPS を設定](#deploy)し、チーム用のドメインでリンクを発行してください。
4. **予算とモデルの利用権限を設定します。** 均等配分、重み付き配分、個人の上限なしのいずれかを選びます。初期設定ではすべてのモデルが利用できます。メンバーごとにルールを設定した場合は、チームの既定値よりもそのルールが優先されます。
5. **各メンバーが個人用 API キーを発行します。** 管理画面の接続ガイドからクライアント設定をコピーします。チームを退出すると、そのチームの個人キーは無効になります。すでに転送されたリクエストの処理は続きます。

<a name="api"></a>

## API 接続

OpenAI 互換クライアントのベース URL を `http://127.0.0.1:8787/v1` に設定し、クライアントの環境変数 `GOSHARE_API_KEY` に**個人キー**を指定します。OpenCode を使う場合は、管理画面の接続ガイドから設定をコピーできます。まずモデル一覧を取得し、利用が許可されているモデルの中からリクエスト形式に対応したものを選びます。

```sh
curl -fsS http://127.0.0.1:8787/v1/models \
  -H "Authorization: Bearer $GOSHARE_API_KEY"
```

<details>
<summary><strong>Chat Completions の応答をストリーミングで受け取る</strong></summary>

Bash で次のコマンドを実行し、モデル ID を入力します。実際に推論を行うため、利用枠を消費します。

```bash
read -r -p "モデル ID を入力してください " MODEL
curl -N http://127.0.0.1:8787/v1/chat/completions \
  -H "Authorization: Bearer $GOSHARE_API_KEY" \
  -H "Content-Type: application/json" \
  -d "$(printf '{"model":"%s","stream":true,"messages":[{"role":"user","content":"こんにちは"}]}' "$MODEL")"
```

</details>

<details>
<summary><strong>Windows PowerShell でモデル一覧を取得する</strong></summary>

```powershell
$headers = @{ Authorization = "Bearer $env:GOSHARE_API_KEY" }
Invoke-RestMethod -Uri "http://127.0.0.1:8787/v1/models" -Headers $headers
```

</details>

| 操作 | メソッドとローカルパス |
| --- | --- |
| モデル一覧 | `GET /v1/models` |
| Chat Completions | `POST /v1/chat/completions` |
| Responses | `POST /v1/responses` |
| Messages | `POST /v1/messages` |

<details>
<summary>上流サービスへの転送先</summary>

左側がゲートウェイのパス、右側が `opencode.ai` の転送先です。

```text
/v1/models             /inference/go/v1/models
/v1/chat/completions   /inference/go/openai/v1/chat/completions
/v1/responses          /inference/go/openai/v1/responses
/v1/messages           /inference/go/anthropic/v1/messages
```

</details>

個人キーは `x-api-key` ヘッダーでも渡せます。GoShare はリクエストを自動的にセッションに関連付けます。リクエストの本文は最大 16 MiB の非圧縮 JSON、応答は JSON または SSE です。上流へのリクエストは 15 分でタイムアウトします。プロトコル変換、WebSocket、画像・音声用の API、Gemini 独自の API には現在対応していません。

<a name="limits"></a>

## 予算の計算

| 期間 | 個人の月間予算に対する割合 | 月額 25 ドルの場合 |
| --- | ---: | ---: |
| 5 時間 | 20% | 5.00 ドル |
| 1 週間 | 50% | 12.50 ドル |
| 1 か月 | 100% | 25.00 ドル |

月間予算をゼロにした場合や、個人の上限を設けない場合でも、利用額は記録されます。上流サービスの利用枠をいずれかの期間で使い切ると、新しい推論リクエストの受付が停止します。オーナーはサブスクリプション設定から手動で同期できます。利用状況の有効期限が切れた場合や取得から 120 秒を超えた場合は、推論前に再取得します。

> [!IMPORTANT]
> **ローカル予算を設定しても、上限を超えることがあります。** 利用額はリクエスト完了後に確定し、次のリクエストの前に予算を確認します。同時実行、長時間の処理、同期の遅れなどが超過の原因になります。追加料金を避けるには、上流サービスで超過分の課金を無効にしてください。

<details>
<summary>集計方法、ログの閲覧権限、トラブルシューティング</summary>

- **集計方法**　リクエストの開始時刻を基準に請求期間を決めます。予算から差し引く金額は `usage.opencode.allowance` を Go の月額枠（Go は月 10 米ドル、上流の allowance ÷ 6）に正規化し、10 億分の 1 米ドル単位で記録します。`usage.opencode.list_cost` はモデルの標準料金、`usage.cost` は内部記録用です。各期間の開始時刻は上流のリセット時刻から推定するため、日数の少ない月や請求期間をまたぐリクエストでは誤差が生じることがあります。
- **利用額の推移**　記録がない日付は補間しません。予測には今期の平均利用額を使います。退会したメンバーの履歴は残ります。ゲートウェイを経由しない利用分は、現在のメンバーに自動配分されません。
- **リクエスト履歴**　メンバー、ステータス、プロトコル、期間で絞り込み、CSV に出力できます。オーナーは全員の明細を、一般メンバーは自分の明細とチーム全体の集計を確認できます。ストリーミングでは最初のトークンが届くまでの時間も記録できます。エラー集計の対象は転送済みのリクエストのみで、`499` はキャンセルを示します。
- **利用額が未確定の場合**　利用情報の欠落、ストリームの中断、処理中の再起動などが原因です。単一の SSE イベントまたは非ストリーミング応答が 4 MiB を超えると、利用情報を読み取れない場合があります。
- **エラーの確認**　`401` は個人キー、`403` はモデルの利用権限を確認してください。`429` の場合は応答内容、個人予算、上流の利用枠、リクエスト頻度を確認してください。

</details>

<a name="deploy"></a>

## 運用とバックアップ

| 環境変数 | 既定値 | 用途 |
| --- | --- | --- |
| `GOSHARE_ADDR` | `127.0.0.1:8787` | 待ち受けアドレス。Compose はホストのループバックアドレスにのみポートを公開します。 |
| `GOSHARE_DATA` | 実行ファイルと同じ場所の `data/` | SQLite データベース、WAL、`master.key` を保存します。コンテナでは `/data` を使います。 |
| `GOSHARE_SECURE` | `0` | HTTPS では `1` に設定し、Cookie の Secure 属性を有効にします。 |

- **チームでの利用**　信頼できる HTTPS リバースプロキシを使います。`Host` は保持し、`X-Real-IP` と `X-Forwarded-For` は上書きします。SSE のバッファリングとリクエスト本文の記録を無効にし、長い応答に十分なタイムアウトを設定してください。プロキシでクライアント IP ごとにレートを制限します。ログインと登録は合計で 1 IP あたり毎分 25 回までです。
- **データの保護**　パスワードは bcrypt でハッシュ化し、セッションはダイジェストのみを保存します。個人キー、招待トークン、上流キーのコピーは AES-256-GCM で暗号化します。リクエストと監査のログは 30 日間保持します。ゲートウェイはリクエスト内容を処理しますが、プロンプトや応答の本文をアプリケーションログに保存しません。出力した CSV にはメンバー情報が含まれることがあります。
- **更新と復元**　データディレクトリごとに 1 インスタンスだけ起動します。更新前にサービスを停止し、データディレクトリまたは名前付きボリューム全体をバックアップします。バックアップは暗号化して別の場所に保管してください。復元時にはデータベースと対応する `master.key` が必要です。バックアップ全体が流出すると認証情報が漏れるおそれがあります。マスターキーを紛失すると以前の認証情報を復号できません。
- **利用範囲**　個人または利用許可を得たチーム向けです。メール認証、パスワードの再設定、複数ノード間の連携には現在対応していません。第三者にサービスを提供する前に [OpenCode の利用規約](https://opencode.ai/legal/terms-of-service)を確認し、必要な書面での許可を取得してください。Go Teams のシートはメンバーごとに管理します。

<a name="dev"></a>

## 開発手順

Go 1.27、Node.js 24、pnpm 10.20.0 を用意します。フロントエンドのソースと唯一のロックファイル `pnpm-lock.yaml` は `web/` にあります。次のコマンドをプロジェクトのルートで実行します。

```sh
pnpm --dir web install --frozen-lockfile
pnpm --dir web test
go vet ./...
```

`pnpm --dir web test` は型チェック、フロントエンドのビルド、Go テスト、Vue テストの順に実行します。`main.go` がコンパイル時に `dist/` を埋め込むため、初めて `go build` を単独で実行する前に `pnpm --dir web run build` を実行してください。

| 作業 | コマンド |
| --- | --- |
| バックエンドのみテスト | `go test ./server` |
| Windows 向けビルド | `pnpm --dir web run release` |
| フロントエンドのホットリロード | バックエンドの起動後、別のターミナルで `pnpm --dir web dev` を実行 |
| 利用量集計のベンチマーク | `go test -bench=Console -benchmem ./server` |

Linux x64 向けにビルドする場合は Bash で次のコマンドを実行します。

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
  go build -trimpath -ldflags="-s -w" -o bin/goshare-linux-amd64 .
```

`server/` にはゲートウェイ、SQLite のスキーマ、マイグレーション、Go テストが入っています。`web/` には Vue の管理画面、コンポーネントテスト、`package.json`、`pnpm-lock.yaml`、静的ファイル `public/` があります。`docs/` には多言語ドキュメント、サードパーティに関する表記、ドキュメント用スクリーンショットが入り、`deploy/` には Docker 設定があります。

## ライセンスと謝辞

GoShare は OpenCode から独立したプロジェクトです。独自のコードには [MIT ライセンス](../LICENSE) が適用されます。フォント、外部ライブラリ、商標の権利と利用条件については、[サードパーティに関する表記](THIRD_PARTY_NOTICES.txt)をご覧ください。

**参考資料と謝辞**　[OpenCode Go](https://opencode.ai/docs/console/go/) · [推論 API](https://opencode.ai/docs/console/api/inference/) · [ゲートウェイ](https://opencode.ai/docs/console/gateways/) · [ikik-api](https://github.com/wenyi401/ikik-api) · [OpenCodeGO-Router](https://github.com/JohnGrubba/OpenCodeGO-Router)

[先頭に戻る](#top)
