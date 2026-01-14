# at.fm: Logging your listen history to AT Protocol

## 何者か

音楽リスニング履歴をAT ProtocolのPDSに保存するためのウェブアプリケーションと、使用しているLexiconスキーマを置いてあります。

### ウェブアプリケーション

ListenBrainz互換APIを通じて、AT ProtocolのPDSにリスニング履歴を送信することができます。

#### 使用法

- 必要な環境変数を設定する
  - ATP_APP_PASSWORD: 使用するユーザーアカウントのアプリパスワード
  - ATP_HANDLE: 使用するユーザーのハンドル（例: guredora.bsky.social)
- リポジトリのルートで以下を実行: 
```
go run main.go
```

- デフォルトでは0.0.0.0:3000で起動します
- 利用したいプレイヤーのListenBrainz送信機能に、使用したサーバーのIpアドレスとポートを指定します
- 音楽を再生すると履歴がPDSに書き込まれます

### lexiconスキーマ

リスニング履歴を保存するレコードのスキーマです。