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
  - 例: `TestService_List`、`TestClient_ResolveChannelID`、`TestWriteMessageList`、`TestValidateListOptions`
  - 同一対象を `TestMessageList` / `TestMessageListLimitSummary` のように分割しない
- 実 traQ を使うテストは `internal/infrastructure/traq` の `traq_test.go` の `TestMain` が起動する compose スタックを使い、`-short` ではスキップする

## アサーション (`require` と `assert` の使い分け)

`require` はテストの前提が崩れて続行できない箇所で即座に fail させるために使い、テストで検証したい事柄そのものは `assert` で検証する。

- `require` を使う箇所（準備段階・前提条件）
  - 一時ファイル・ディレクトリ・フィクスチャの作成（`os.WriteFile`・`os.MkdirAll`・`os.CreateTemp` など）
  - テスト用サーバー・クライアント・ハーネスの構築やヘルパー内の前提チェック
  - 検証対象の操作より前に必要な事前状態づくり（例: ログアウト検証前のログイン、期限切れデータの事前保存、検索検証前のメッセージ投稿など）
- `assert` を使う箇所（検証対象そのもの）
  - テスト対象 (SUT) の戻り値・副作用・エラー有無 (`assert.NoError` / `assert.Error` / `assert.ErrorIs` / `assert.ErrorAs` など) を含むすべての検証
  - SUT が出力したファイルの存在・権限・内容を `os.Stat` や `os.ReadFile` で確認する処理も副作用の検証にあたるため、`if assert.NoError(t, err) { ... }` を使う
  - 1つの検証が失敗しても同一テスト内の独立した他の検証を継続でき、原因をまとめて把握できる
- 検証フェーズでパニックを防ぐ書き方
  - 後続行でポインタ参照やスライス添字アクセス・エラー型のフィールド参照を行う場合も `require` に頼らず、専用マッチャや `if assert.XXX(...)` でガードする
    - エラー文言の検証: `assert.ErrorContains(t, err, "...")`
    - エラー型とフィールドの検証: `if assert.ErrorAs(t, err, &ec) { assert.Equal(t, exit.Usage, ec.Code) }`
    - ポインタ・スライス要素の検証: `if assert.NotNil(t, msg) { ... }` / `if assert.Len(t, items, 1) { ... }`
- 別 goroutine や `t.Cleanup` 内では `t.FailNow()` を呼ぶ `require` は使わない
