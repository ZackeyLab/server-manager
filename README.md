# ServerManager

GoとGinを使用したサーバー管理システムです。
ホストマシンの稼働状況の監視やDockerコンテナの管理を目的とします。

## 目次

- [ディレクトリ構成](#ディレクトリ構成)
- [Dockerfile](#dockerfile)
- [Docker Compose](#docker-compose)
- [環境変数](#環境変数)
- [API仕様](#api仕様)
- [関連ドキュメント](#関連ドキュメント)

## ディレクトリ構成

```text
.
├── handlers/       # リクエスト・レスポンス処理
├── middleware/     # ミドルウェア
├── routes/         # ルーティング
├── services/       # ビジネスロジック
├── main.go         # エントリーポイント
├── go.mod          # モジュール定義
├── go.sum          # 依存パッケージのチェックサム
├── Dockerfile      # コンテナイメージ定義
├── compose.yaml    # コンテナ構成定義
├── .env.example    # 環境変数ファイルのひな形
├── .dockerignore
├── .gitignore
└── README.md
```

## Dockerfile

| 項目 | 内容 |
| --- | --- |
| ベースイメージ | golang |
| フレームワーク | Gin |
| 作業ディレクトリ | /app |
| 内部ポート | 8080 |
| 起動コマンド | `go run .` |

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

## 環境変数

| 環境変数 | 開発環境 | 本番環境 |
| --- | --- | --- |
| COMPOSE_PROJECT_NAME | server-manager | server-manager |
| BIND_IP | 0.0.0.0 | 0.0.0.0 |
| MANAGER_PORT | 9000 | 9000 |
| RESTART_POLICY | no | unless-stopped |
| TZ | Asia/Tokyo | Asia/Tokyo |
| GIN_MODE | debug | release |
| API_KEY | 任意の秘密鍵 | ランダムな秘密鍵 |

ServerManagerの公開ポートは9000番で固定します。

環境変数の詳細は `.env.example` を参照してください。

## API仕様

### エンドポイント一覧

| メソッド | エンドポイント | 認証 | 概要 |
| --- | --- | --- | --- |
| GET | `/health` | 不要 | ヘルスチェック |
| GET | `/api/health` | 必要 | ヘルスチェック |
| GET | `/api/cpu` | 必要 | CPU情報の取得 |
| GET | `/api/memory` | 必要 | メモリ情報の取得 |

### 認証

認証が必要なAPIには、リクエストヘッダーに
`X-API-Key` を設定する。

```bash
curl http://localhost:9000/api/health \
    -H "X-API-Key: YOUR_API_KEY"
```

### ヘルスチェック

`GET /health` または `GET /api/health`

#### レスポンス

```json
{
    "status": "ok"
}
```

### CPU情報の取得

`GET /api/cpu`

#### レスポンス

```json
{
    "name": "Intel(R) Core(TM) i7-9700 CPU @ 3.00GHz",
    "cores": 8,
    "usage": 0.75,
    "temperature": null
}
```

| キー | 型 | 説明 |
| --- | --- | --- |
| name | string | CPU名称 |
| cores | integer | 論理コア数 |
| usage | number | CPU使用率（%） |
| temperature | number / null | CPU温度（℃） |

- CPU使用率は500ミリ秒間隔の測定結果から算出する。
- CPU名称を取得できない場合は `Unknown` を返す。
- CPU温度を取得できない場合は `null` を返す。

### メモリ情報の取得

`GET /api/memory`

#### レスポンス

```json
{
    "total": 16693555200,
    "used": 2932961280,
    "usage": 17.57
}
```

| キー | 型 | 説明 |
| --- | --- | --- |
| total | integer | 総容量（Byte） |
| used | integer | 使用容量（Byte） |
| usage | number | メモリ使用率（%） |

使用容量は `MemTotal` から `MemAvailable` を
差し引いて算出する。

### エラーレスポンス

| ステータスコード | 説明 |
| --- | --- |
| 200 | 正常終了 |
| 401 | 認証エラー |
| 500 | サーバー内部エラー |

#### 認証エラー

```json
{
    "message": "Unauthorized"
}
```

## 関連ドキュメント

- [ZackeyLab 共通ドキュメント](https://github.com/ZackeyLab/.github)