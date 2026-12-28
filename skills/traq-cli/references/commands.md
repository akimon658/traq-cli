# traq-cli コマンドリファレンス

`traq` の各コマンド・フラグ・出力形式の一覧。

## グローバルフラグ

| フラグ | 環境変数 | 説明 |
|---|---|---|
| `--token <TOKEN>` | `TRAQ_ACCESS_TOKEN` | 使用するトークン (保存済みトークンを一時的に上書き) |
| `--origin <URL>` | `TRAQ_ORIGIN` | traQ サーバーの origin (既定 `https://q.trap.jp`) |
| `--client-id <ID>` | `TRAQ_CLIENT_ID` | OAuth2 クライアント ID (省略時は埋め込みの既定値) |

優先順位は `--token` > `TRAQ_ACCESS_TOKEN` > keyring / 保存ファイル。`--origin` / `--client-id` もフラグが優先される。

## auth

```sh
traq auth login --browser [--scope read|read,write]
traq auth login --manual [--scope read|read,write]
traq auth login --token <TOKEN>
traq auth complete <URL>
traq auth logout
traq auth status
```

認証手順・スコープ・トークン管理の詳細は [`setup-and-auth.md`](setup-and-auth.md) を参照。

## user

```sh
traq user me
```

認証中ユーザー自身の情報を表示する。

## channel

```sh
traq channel unread
traq channel list [チャンネル] [flags]
```

### unread

未読チャンネルを **DM / メンション / 通知オン / お気に入り / その他** の順に表示する。各グループ内は未読の更新が新しい順で、チャンネル名と未読件数を出力する。フラグは無い (`read` スコープで実行可能)。

### list

`[チャンネル]` は公開チャンネル UUID か `#general/a/b` 形式のパス (`#`・末尾 `/` は省略可、大文字・小文字を区別しない)。省略時 (または `#` / `/` / `#/`) はトップレベルを表示する。起点自体は出力に含めない。一覧は深さ優先・兄弟名順 (大文字・小文字を区別しない、同値は厳密名順・ID 順) で並ぶ。該当が無いときは何も出力しない (終了コード 0)。`read` スコープで実行可能。

| フラグ | 既定 | 説明 |
|---|---|---|
| `--expand` | false | 配下の子孫チャンネルを再帰的に列挙する |
| `--include-archived` | false | アーカイブ済みチャンネルを含める (既定ではアーカイブ済みチャンネルとその配下は除外され、`--expand` 時は配下ごと刈り込む) |

## message

- `<チャンネル>` は UUID か `#general/a/b` 形式のパス (`#` は省略可、パスは大文字・小文字を区別しない)。
- `<日時>` (`--since` / `--until` / `--after` / `--before`) は RFC3339 (`2026-01-02T15:04:05+09:00` 等)、タイムゾーン省略の日時 (`2026-01-02 15:04` / `2026-01-02T15:04:05`)、日付のみ (`2026-01-02`) を受け付ける。タイムゾーン省略時はローカルタイムゾーン、日付のみはその日の `00:00:00` として解釈する。

### send

```sh
traq message send <チャンネル> <本文>...
```

本文は複数引数を空白で連結して投稿し、投稿結果をメッセージ一覧と同じ形式で表示する。`write` スコープが必要。

### get

```sh
traq message get <message-id>
```

メッセージ UUID を指定して 1 件取得する。

### list

```sh
traq message list <チャンネル> [flags]
```

| フラグ | 既定 | 説明 |
|---|---|---|
| `--limit <n>` | 10 | 取得件数 |
| `--since <日時>` | - | 取得範囲の開始日時 |
| `--until <日時>` | - | 取得範囲の終了日時 |
| `--inclusive` | false | 時間範囲の端を含める |
| `--show-unread` | true | 「ここから未読」区切りを表示する |
| `--unread-only` | false | 未読メッセージだけを表示する |

- 表示は常に古い順 (時系列) になる。取得方向は `--since` / `--until` / `--unread-only` から自動で決まる。
  - 範囲未指定または `--until` のみ: 最新 (または `--until`) から古い方向へ `--limit` 件を取得する。
  - `--since` 指定時 (`--until` と併用時も含む) または `--unread-only` 指定時: 範囲の先頭から新しい方向へ `--limit` 件を取得する。
- ページ送りは、表示された先頭メッセージの時刻を `--until` に、末尾メッセージの時刻を `--since` に指定する (`--inclusive` は既定 false のため、通常は境界時刻のメッセージ自体は含まれない)。
- `--unread-only` は未読の最古日時以降に範囲を限定し、未読の先頭から `--limit` 件を取得する (`--since` と併用時は新しい方を採用、境界を含むため `--inclusive` は無視)。未読が無い場合は「未読0件」の 1 行のみ。bot トークンでは常に未読 0 件。
- 未読がある場合、既読との境目に `----- ここから未読 (N件) [mentionあり] -----` のような区切りが入る。

### search

```sh
traq message search [word] [flags]
```

`[word]` は Simple-Query-String-Syntax (例: `"phrase match" +(foo|bar) -baz`)。

| フラグ | 既定 | 説明 |
|---|---|---|
| `--in <チャンネル>` | - | チャンネル UUID か `#パス` (パスは大文字・小文字を区別しない) |
| `--from <ユーザー>` | - | 投稿者 (UUID / `@name`、カンマ区切り・繰り返し可、ユーザー名は大文字・小文字を区別しない) |
| `--to <ユーザー>` | - | メンション先 (同上) |
| `--after <日時>` | - | 投稿日時の下限 |
| `--before <日時>` | - | 投稿日時の上限 |
| `--citation <uuid>` | - | 引用元メッセージ UUID |
| `--bot` | - | bot 投稿で絞り込み (`--bot=false` で人間のみ) |
| `--has-url` | - | URL を含む投稿に絞る |
| `--has-attachments` | - | 添付ファイル付き投稿に絞る |
| `--has-image` / `--has-video` / `--has-audio` | - | 添付種別で絞る |
| `--limit <n>` | 10 | 取得件数 (1–100) |
| `--offset <n>` | 0 | 読み飛ばす件数 (0–9900) |
| `--sort <key>` | `created` | 並び替えの基準 (`created` / `updated`) |
| `--order asc\|desc` | `desc` | 表示順 (`asc` は古い順、`desc` は新しい順) |

- 真偽値フィルタは指定したときだけ有効 (`--bot=false` で偽のみに絞る)。
- 検索結果は総ヒット数つきで表示される。
- `--sort` (`created` / `updated`) と `--order` (`asc` / `desc`) で指定した順序のまま表示する。既定は `--sort created --order desc` (新しい順)。

## file

```sh
traq file download <file-id> [--out <path>] [--force]
```

- `<file-id>` はファイル UUID。
- `--out` は保存先のファイルパスまたはディレクトリ。省略時はカレントディレクトリに元のファイル名で保存する。既存ディレクトリを指定するとその中に元のファイル名で保存する。
- `--force` を付けない限り既存ファイルは上書きしない。保存先の親ディレクトリは自動作成しない。

## 出力形式 (message list / search / get)

```
2026-01-02T15:04:05+09:00 @alice (Alice) id:xxxxxxxx-... [edited] [pinned] [to you]
  本文 (メンションは @name に展開され、自分宛ては [to you] が付く)
  <引用がある場合はここに展開>
添付ファイル
  report.pdf (application/pdf, 12345 bytes, id:yyyyyyyy-...)
スタンプ
  :tada: ×3 @alice (2), @bob
```

- 添付ファイル行の `id:` の UUID をそのまま `traq file download` に渡せる。
- スタンプはスタンプ ID ごとに集約され、最初に押された順に並ぶ。

## 終了コード

| コード | 意味 |
|---|---|
| 0 | 成功 |
| 1 | 実行時エラー |
| 2 | 使い方の誤り |
| 3 | 未認証 |
| 4 | スコープ不足 |
