# テスト構成

## 方針

- 個別機能は各層の単体テストで検証する
- 対象外の層はモックする
- 実 traQ が必要な確認は `internal/infrastructure/traq` に寄せる。`ui/cli` で実サーバーは叩かない

## 層とモック境界

- 各層の純粋な `Validate`・`Parse` 系 (`foundation` / `view` / `ui/cli` のフラグ解析など): 引数→戻り値の検証。モックなし
- `foundation/text` の WASM 境界: 通常はテストで呼ばない。自前ロジック (ソース書き換え・2パス協調) は関数注入とフィクスチャで検証する。WASM ランタイム自体の動作確認は `wasm_test.go` の平文往復のみ許可し、パース仕様は検証しない
- `ui/view`: `foundation/text.MockParser` (mockgen 生成) でパース結果を差し替え、レイアウト・目印・エラー伝播を検証する。パース自体の正しさは見ない
- `domain`: `domain/traq.Client` (実装は `infrastructure/traq.ClientImpl`) を mockgen 生成の `MockClient` で差し替える。API 越し・表示は見ない
- `infrastructure/traq`: 実 traQ (Testcontainers) への薄い往復で検証する。`Store` は `domain/auth` の `MockStore` を使う。PKCE・コールバック・セッション等の純粋部品は `domain/auth` の単体に委ねる
- `domain/auth`・`infrastructure/credential`・`infrastructure/session`: PKCE・`ParseCallback`・`Token`・`Store`・`SessionStore` の単体。traQ 通信の知識は持たない
- `ui/cli`: コマンド配線は `domain/traq.MockClient` を `resolve` 注入で差し替えて引数受け渡し・終了コードを検証する。出力内容は検証しない (内容は `view` 側で検証)。HTTP・実サーバーは使わない

## 配置・命名規約

- 対象と同パッケージの `*_test.go` に置く
- テスト関数は対象メソッド・関数ごとに1つ作り、ケースは `t.Run` サブテストに書く
  - 例: `TestService_List`、`TestClient_ResolveChannelID`、`TestWriteMessageList`、`TestValidateFileID`
  - 同一対象を `TestMessageList` / `TestMessageListLimitSummary` のように分割しない
- 実 traQ を使うテストは `internal/infrastructure/traq` の `traq_test.go` の `TestMain` が起動する compose スタックを使い、`-short` ではスキップする
