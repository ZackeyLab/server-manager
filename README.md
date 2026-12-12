# TemplateManager（Go）

GoとGinを使用したManager開発用テンプレートです。

## 目次

- [ディレクトリ構成](#ディレクトリ構成)
- [Dockerfile](#dockerfile)
- [Docker Compose](#docker-compose)
- [環境構築](#環境構築)
- [API仕様](#api仕様)
- [起動・停止](#起動停止)

## ディレクトリ構成

```text
.
├── handlers/       # リクエスト・レスポンス処理
├── middleware/     # 認証・共通処理
├── routes/         # ルーティング
├── services/       # ビジネスロジック
├── main.go         # エントリーポイント
├── go.mod          # モジュール定義
├── go.sum          # 依存パッケージのチェックサム
├── Dockerfile
├── compose.yaml
├── .dockerignore
├── .gitignore
├── .env.example
└── README.md
```

## Dockerfile

| 項目 | 内容 |
| --- | --- |
| ベースイメージ | golang |
| 言語 | Go |
| フレームワーク | Gin |
| 作業ディレクトリ | /app |
| 内部ポート | 8080 |
| 起動コマンド | go run . |

## Docker Compose

| 項目 | 内容 |
| --- | --- |
| サービス名 | manager |
| ビルドコンテキスト | . |
| バインドIPアドレス | ${BIND_IP} |
| 公開ポート | ${MANAGER_PORT} |
| 内部ポート | 8080 |
| ボリューム | .:/app |
| 環境変数ファイル | .env |
| 再起動ポリシー | ${RESTART_POLICY} |

## 環境構築

### 1. 環境変数ファイルの作成

```bash
cp .env.example .env
```

### 2. 環境変数の設定

使用する環境に応じて `.env` を編集します。

| 環境変数 | 開発環境 | 本番環境 |
| --- | --- | --- |
| COMPOSE_PROJECT_NAME | プロジェクト名 | プロジェクト名 |
| BIND_IP | 0.0.0.0 | 0.0.0.0 |
| MANAGER_PORT | 9001～9999 | 9001～9999 |
| RESTART_POLICY | no | unless-stopped |
| TZ | Asia/Tokyo | Asia/Tokyo |
| GIN_MODE | debug | release |
| API_KEY | 任意の秘密鍵 | ランダムな秘密鍵 |

9000番はServerManager専用とします。

### 3. APIキーの生成

以下のコマンドでAPIキーを生成します。

```bash
openssl rand -hex 32
```

生成された値を `.env` の `API_KEY` に設定します。

### 4. コンテナのビルド・起動

```bash
docker compose up -d --build
```

初回起動時は、依存パッケージのダウンロードおよび
コンパイルに時間がかかる場合があります。

### 5. 動作確認

```bash
curl http://localhost:9001/health
```

以下のレスポンスが返されれば正常です。

```json
{
    "status": "ok"
}
```

## API仕様

### エンドポイント一覧

| メソッド | エンドポイント | 認証 | 内容 |
| --- | --- | --- | --- |
| GET | /health | 不要 | ヘルスチェック |
| GET | /api/health | 必要 | 認証付きヘルスチェック |

### API認証

認証が必要なAPIでは、リクエストヘッダーに
`X-API-Key` を設定します。

```bash
curl http://localhost:9001/api/health \
    -H "X-API-Key: 設定したAPIキー"
```

| 認証状態 | HTTPステータス |
| --- | --- |
| 認証成功 | 200 OK |
| APIキー未指定 | 401 Unauthorized |
| APIキー不一致 | 401 Unauthorized |

APIキーは外部に公開しないでください。
外部ネットワークを経由する場合はHTTPSを使用してください。

## 起動・停止

| 操作 | コマンド |
| --- | --- |
| ビルド | `docker compose build` |
| 起動 | `docker compose up -d` |
| 停止 | `docker compose stop` |
| 再起動 | `docker compose restart` |
| 再作成 | `docker compose up -d --force-recreate` |
| コンテナ削除 | `docker compose down` |
| 状態確認 | `docker compose ps` |
| ログ確認 | `docker compose logs -f manager` |