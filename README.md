# go-contact-api

Go（標準ライブラリのみ）で作った、Webサイト用の**お問い合わせフォームAPI**です。
コーポレートサイトやLPの問い合わせフォームの受け口として使うことを想定しています。

## 機能

- `POST /api/contact` … お問い合わせの受付（JSON）
  - 入力チェック（必須・文字数・メール形式）と、項目ごとのエラーメッセージ返却
  - 想定外の項目を含むリクエストやサイズの大きすぎるリクエストを拒否
  - 同じIPからの連続送信を制限（1分間に5回まで）
- `GET /api/contacts` … 受付一覧の取得（管理用トークンで保護）
- `GET /healthz` … ヘルスチェック
- `GET /` … 動作確認用のお問い合わせフォーム画面（HTML/CSS/JavaScript）

## 技術的なポイント

- 外部ライブラリを使わず、Go 1.22 以降の `net/http` のルーティングで実装
- 保存先を `Store` インターフェースにして、メモリ保存からDBへ差し替えやすい設計
- `sync.Mutex` で複数リクエストからの同時アクセスに対応
- トークン比較は `crypto/subtle` で時間差攻撃に配慮
- サーバーにタイムアウトを設定
- `httptest` を使ったテーブル駆動テスト、GitHub Actions で自動テスト

## 動かし方

```bash
go run .
# → http://localhost:8080 でフォーム画面が開きます
```

管理用の一覧を見る場合:

```bash
ADMIN_TOKEN=任意の文字列 go run .
curl http://localhost:8080/api/contacts -H "Authorization: Bearer 任意の文字列"
```

## API の例

```bash
curl -X POST http://localhost:8080/api/contact \
  -H "Content-Type: application/json" \
  -d '{"name":"山田太郎","email":"taro@example.com","company":"株式会社サンプル","message":"HP制作の見積もりをお願いします"}'
```

入力エラー時（422）:

```json
{
  "error": "入力内容に誤りがあります",
  "fields": { "email": "メールアドレスの形式が正しくありません" }
}
```

## テスト

```bash
go test ./...
```

## ファイル構成

| ファイル | 内容 |
| --- | --- |
| `main.go` | 起動処理・サーバー設定 |
| `handler.go` | ルーティング・各API・送信回数制限 |
| `contact.go` | データ定義・入力チェック・保存処理 |
| `handler_test.go` | テスト |
| `static/index.html` | 動作確認用フォーム |

## 作者

高橋英貴（[HTcorporation](https://ht1129-shop.com)）
