# インストールと認証

## インストール

```sh
go install github.com/akimon658/traq-cli/cmd/traq@latest
```

- バイナリ名は `traq`。`$(go env GOPATH)/bin` に配置されるため、PATH に通っていることを確認する。
- `version` サブコマンドは無い。ビルド情報は `go version -m "$(command -v traq)"` で確認できる。

## 認証方式

読み取り専用の `read` スコープを既定とし、投稿など書き込みが必要な場合のみ `read,write` を指定する。traQ のスコープはフラットなため、`write` に `read` は含まれない。

```sh
# OAuth: 同マシンでブラウザを開ける場合
traq auth login --browser --scope read

# OAuth: ヘッドレス / SSH 先などブラウザを開けない場合 (2 ステップ)
traq auth login --manual --scope read
traq auth complete "<リダイレクト先の URL>"

# Bot トークン / 手動取得した OAuth トークンを直接登録
traq auth login --token <TOKEN>
```

- `--browser` / `--manual` / `--token` は排他 (併用すると exit 2)。
- `--token` は bot トークンと OAuth トークンの両方を受け付け、`/users/me` で種別を自動判別する。
- 既定の `https://q.trap.jp` 以外のインスタンスを使う場合は `--origin` (`TRAQ_ORIGIN`) や `--client-id` (`TRAQ_CLIENT_ID`) を指定する。

### ヘッドレスログイン (`--manual` + `auth complete`)

1. `traq auth login --manual --scope read` を実行する。ブラウザは開かれず、認可 URL と完了コマンドが表示されて終了する。
2. 認可 URL をユーザーに渡す。ユーザーがブラウザで承認すると `http://127.0.0.1/callback?...` にリダイレクトされる (ページが表示できずエラーになるが正常)。
3. ユーザーからアドレスバーの URL 全体 (またはクエリ文字列) を受け取り、`traq auth complete "<URL>"` を実行する。`signed in: @user scopes: read` のように出力されれば完了。

- 認可コードの有効期限は約 5 分、`login --manual` のセッションは 15 分 (`~/.config/traq-cli/login-session.json`、0600)。期限切れや再実行時は `login --manual` からやり直す。
- 同マシンのブラウザが使える場合は `--browser` を使うと `127.0.0.1` のエフェメラルポートでコールバックを待機する (タイムアウト 5 分)。

## トークンの管理

- **解決順**: `--token` > `TRAQ_ACCESS_TOKEN` > keyring / 保存ファイル。
- **保存先**: keyring (service 名 `traq-cli`) を優先し、利用できない環境では `~/.config/traq-cli/credentials` (0600、ディレクトリ 0700) に保存する。`traq auth status` で `storage: file` と表示されても正常。
- **ログアウト**: `traq auth logout` は OAuth トークンならサーバー側でも失効 (`/oauth2/revoke`) させてローカル削除する。bot トークンはローカル削除のみ。
- **有効期限と更新**: アクセストークンの有効期限は既定 365 日。refresh token が発行されている環境では 401 時に 1 回だけ自動更新を試み、失敗したら再ログインを促す。
- **事前スコープチェック**: OAuth トークンのみ実行前にスコープを検証し、不足時は exit 4 で停止する。bot トークンや `--token` 指定時は事前検証せずサーバーの 403 を返す。

## 疎通確認

```sh
traq auth status
traq user me
```

`auth status` では `origin` / `source` / `method` / `user` / `userId` / `scopes` / `expiresAt` を確認できる。
