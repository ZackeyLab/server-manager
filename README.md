# ServerManager

GoとGinを使用したサーバー管理システムです。
ホストマシンの構成情報や稼働状況の監視、
Dockerコンテナの管理を目的とします。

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
├── handlers/
│   ├── containers.go
│   ├── health.go
│   ├── status.go
│   └── system.go
├── middleware/
│   └── auth.go
├── models/
│   ├── capacity.go
│   ├── container.go
│   ├── status.go
│   └── system.go
├── routes/
│   └── api.go
├── services/
│   ├── container.go
│   ├── metrics.go
│   ├── network.go
│   ├── status.go
│   └── system.go
├── main.go
├── go.mod
├── go.sum
├── Dockerfile
├── compose.yaml
├── .env.example
├── .dockerignore
├── .gitignore
└── README.md
```

| ディレクトリ | 役割 |
| --- | --- |
| handlers | リクエスト・レスポンス処理 |
| middleware | 認証などの共通処理 |
| models | データ構造の定義 |
| routes | ルーティング |
| services | 情報取得・計算・外部API連携 |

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
| ネットワーク | デフォルト（Bridge） |
| 環境変数ファイル | .env |
| 再起動ポリシー | ${RESTART_POLICY} |

### ボリューム

| ホスト側 | コンテナ側 | 用途 |
| --- | --- | --- |
| . | /app | アプリケーション |
| /proc | /host/proc | ホストの稼働情報 |
| /sys | /host/sys | ハードウェア情報 |
| / | /host/root | ホストの構成情報 |
| ${HOST_STORAGE_PATH} | /host/storage | ストレージ容量 |
| /var/run/docker.sock | /var/run/docker.sock | Docker API |

アプリケーション以外のボリュームは、
読み取り専用（ro）でマウントします。

ただし、Dockerソケットの読み取り専用マウントは、
Docker APIの操作権限を制限するものではありません。
ServerManagerは信頼できるネットワーク内で運用してください。

## 環境変数

| 環境変数 | 開発環境 | 本番環境 |
| --- | --- | --- |
| COMPOSE_PROJECT_NAME | server-manager | server-manager |
| BIND_IP | 0.0.0.0 | 0.0.0.0 |
| MANAGER_PORT | 9000 | 9000 |
| RESTART_POLICY | no | unless-stopped |
| TZ | Asia/Tokyo | Asia/Tokyo |
| GIN_MODE | debug | release |
| HOST_STORAGE_PATH | / | / |
| API_KEY | 任意の秘密鍵 | ランダムな秘密鍵 |

ServerManagerの標準公開ポートは9000番とします。
公開ポートは環境変数で変更できます。

環境変数の詳細は `.env.example` を参照してください。

## API仕様

### エンドポイント一覧

| メソッド | エンドポイント | 認証 | 概要 |
| --- | --- | --- | --- |
| GET | `/health` | 不要 | ヘルスチェック |
| GET | `/api/health` | 必要 | ヘルスチェック |
| GET | `/api/status` | 必要 | 稼働情報の取得 |
| GET | `/api/system` | 必要 | 構成情報の取得 |
| GET | `/api/containers` | 必要 | コンテナ一覧の取得 |

### 認証

認証が必要なAPIには、リクエストヘッダーに
`X-API-Key` を設定します。

```bash
curl http://localhost:9000/api/health \
    -H "X-API-Key: YOUR_API_KEY"
```

### データ規格

| 項目 | 単位 |
| --- | --- |
| 容量 | Byte |
| 通信速度 | Byte/s |
| CPU使用率 | %（0～100） |
| CPU温度 | ℃ |
| CPU周波数 | Hz |
| 稼働時間 | 秒 |
| IPアドレス | CIDR形式 |

容量の単位変換、使用率、残容量などの計算は、
原則としてクライアント側で行います。

CPU使用率およびネットワーク通信速度は、
ServerManager側で算出します。

### ヘルスチェック

`GET /health` または `GET /api/health`

#### レスポンス

```json
{
    "status": "ok"
}
```

### 稼働情報の取得

`GET /api/status`

ホストマシンの動的な稼働情報を取得します。
ダッシュボードなどでの定期的な取得を想定しています。

#### レスポンス

```json
{
    "system": {
        "uptime": 86400
    },
    "cpu": {
        "usage": 24.5,
        "temperature": 48.2
    },
    "memory": {
        "total": 8589934592,
        "used": 3221225472
    },
    "swap": {
        "total": 2147483648,
        "used": 0
    },
    "storage": {
        "total": 500000000000,
        "used": 120000000000
    },
    "network": {
        "rx_rate": 125000,
        "tx_rate": 32000
    }
}
```

#### System

| キー | 型 | 説明 |
| --- | --- | --- |
| uptime | integer | ホストOSの稼働時間（秒） |

ホストOSの再起動によってリセットされます。
コンテナの再起動ではリセットされません。

#### CPU

| キー | 型 | 説明 |
| --- | --- | --- |
| usage | number | CPU全体の使用率（%） |
| temperature | number / null | CPU温度（℃） |

CPU使用率は約500ミリ秒間隔の測定結果から算出します。
CPU温度を取得できない場合は `null` を返します。

#### Memory / Swap / Storage

| キー | 型 | 説明 |
| --- | --- | --- |
| total | integer | 総容量（Byte） |
| used | integer | 使用容量（Byte） |

- メモリ使用量は `MemTotal - MemAvailable` で算出します。
- スワップ使用量は `SwapTotal - SwapFree` で算出します。
- ストレージは `HOST_STORAGE_PATH` が属するファイルシステムを対象とします。
- スワップが無効の場合は総容量・使用容量ともに0を返します。

#### Network

| キー | 型 | 説明 |
| --- | --- | --- |
| rx_rate | integer | 受信速度（Byte/s） |
| tx_rate | integer | 送信速度（Byte/s） |

約500ミリ秒間隔の累計通信量の差分から算出します。

物理ネットワークインターフェースの通信速度を合算し、
Dockerなどの仮想インターフェースは集計対象外とします。

### 構成情報の取得

`GET /api/system`

ホストマシンの静的・準静的な構成情報を取得します。
サーバー詳細画面などでの取得を想定しています。

#### レスポンス

```json
{
    "system": {
        "hostname": "raspberrypi",
        "os": "Ubuntu",
        "kernel": "6.x",
        "architecture": "arm64"
    },
    "cpu": {
        "name": "ARM Cortex-A76",
        "cores": 4,
        "threads": 4,
        "max_frequency": 2400000000
    },
    "memory": {
        "total": 8589934592
    },
    "swap": {
        "total": 2147483648
    },
    "storage": {
        "total": 500000000000
    },
    "network": [
        {
            "interface": "eth0",
            "mac_address": "aa:bb:cc:dd:ee:ff",
            "ipv4": [
                "192.168.1.101/24"
            ],
            "ipv6": [
                "fe80::1234/64"
            ]
        }
    ]
}
```

#### System

| キー | 型 | 説明 |
| --- | --- | --- |
| hostname | string | ホスト名 |
| os | string | OS名称 |
| kernel | string | カーネルバージョン |
| architecture | string | CPUアーキテクチャ |

アーキテクチャはコンテナの実行環境から取得します。
ホストとコンテナのアーキテクチャが同一であることを前提とします。

#### CPU

| キー | 型 | 説明 |
| --- | --- | --- |
| name | string | CPU名称 |
| cores | integer | 物理コア数 |
| threads | integer | 論理CPU数 |
| max_frequency | integer / null | 最大周波数（Hz） |

- CPU名称を取得できない場合は `Unknown` を返します。
- 物理コア数を取得できない場合は0を返します。
- 最大周波数を取得できない場合は `null` を返します。

#### Memory / Swap / Storage

| キー | 型 | 説明 |
| --- | --- | --- |
| total | integer | 総容量（Byte） |

#### Network

| キー | 型 | 説明 |
| --- | --- | --- |
| interface | string | インターフェース名称 |
| mac_address | string | MACアドレス |
| ipv4 | array | IPv4アドレス一覧 |
| ipv6 | array | IPv6アドレス一覧 |

ネットワーク情報はインターフェース単位で取得します。
IPアドレスが存在しない場合は空配列を返します。

#### ネットワーク構成情報の準備

Bridge Network環境でホスト側のネットワーク構成を
取得するため、ホストOS上で以下を実行します。

```bash
sudo mkdir -p /var/lib/server-manager

sudo sh -c 'ip -j address show > /var/lib/server-manager/network.json.tmp && mv /var/lib/server-manager/network.json.tmp /var/lib/server-manager/network.json'
```

ネットワーク構成を変更した場合は再生成してください。
ファイルが存在しない場合、構成情報APIはエラーを返します。

### コンテナ一覧の取得

`GET /api/containers`

ホストマシン上のDockerコンテナ一覧を取得します。
停止中のコンテナも取得対象とします。

#### レスポンス

```json
[
    {
        "id": "0123456789abcdef",
        "names": [
            "/server-manager-manager-1"
        ],
        "image": "server-manager-manager",
        "state": "running",
        "status": "Up 2 hours",
        "labels": {
            "com.docker.compose.project": "server-manager",
            "com.docker.compose.service": "manager"
        },
        "ports": [
            {
                "ip": "0.0.0.0",
                "privatePort": 8080,
                "publicPort": 9000,
                "type": "tcp"
            }
        ]
    }
]
```

| キー | 型 | 説明 |
| --- | --- | --- |
| id | string | コンテナID |
| names | array | コンテナ名称一覧 |
| image | string | イメージ名称 |
| state | string | 稼働状態 |
| status | string | 詳細な稼働状態 |
| labels | object | コンテナラベル |
| ports | array | ポート情報一覧 |

#### Port

| キー | 型 | 説明 |
| --- | --- | --- |
| ip | string | バインドIPアドレス |
| privatePort | integer | 内部ポート |
| publicPort | integer | 公開ポート |
| type | string | プロトコル |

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

#### サーバー内部エラー

```json
{
    "message": "Error details"
}
```

## 関連ドキュメント

- [ZackeyLab 共通ドキュメント](https://github.com/ZackeyLab/.github)
- [ServerApp](https://github.com/ZackeyLab/server-app)