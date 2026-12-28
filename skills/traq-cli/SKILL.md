---
name: traq-cli
description: traQ のメッセージ・チャンネル・ユーザー・添付ファイルを traq-cli で取得・検索・投稿するときに使う。
license: 0BSD
---

# traq-cli

[traQ](https://github.com/traPtitech/traQ) を操作する CLI ツール (`traq`)。

- コマンド・フラグ・出力形式の詳細: [`references/commands.md`](references/commands.md)
- 未インストール時や未認証 (exit 3) のセットアップ・認証手順: [`references/setup-and-auth.md`](references/setup-and-auth.md)

## コマンド早見表

| 目的 | コマンド |
|---|---|
| 未読チャンネル一覧 | `traq channel unread` |
| チャンネル一覧 | `traq channel list [チャンネル]` |
| チャンネルのメッセージ一覧 | `traq message list <チャンネル>` |
| メッセージ 1 件取得 | `traq message get <message-id>` |
| メッセージ検索 | `traq message search [word]` |
| メッセージ投稿 (`write` スコープ) | `traq message send <チャンネル> <本文>...` |
| 添付ファイル取得 | `traq file download <file-id>` |
| 自分のユーザー情報 | `traq user me` |
| 認証状態の確認 | `traq auth status` |

- `<チャンネル>` はチャンネル UUID か `#general/a/b` 形式のパス (`#` は省略可、パスは大文字・小文字を区別しない)。
- `<message-id>` / `<file-id>` は UUID。

## 出力の読み方

`message list` / `message search` / `message get` は以下の形式で出力される。

- ヘッダ: `RFC3339 @user (DisplayName) id:<uuid> [edited] [pinned] [to you]`
  - 自分宛てのメンション (自分を含むロール宛てを含む) には `[to you]` が付く。
- 本文の後に引用、`添付ファイル` (`名前 (mime, bytes, id:<uuid>)`)、`スタンプ` 行が続く。
  - 添付ファイル行の `id:` の UUID をそのまま `traq file download` に渡せる。
  - スタンプ行が多いときは読み取り前にフィルタして除くとトークンを節約できる。

## 終了コード

| コード | 意味 |
|---|---|
| 0 | 成功 |
| 1 | 実行時エラー (API エラー等) |
| 2 | 使い方の誤り (フラグ・引数不正) |
| 3 | 未認証 (ログインが必要) |
| 4 | スコープ不足 (`read` トークンで `write` コマンドを実行等) |

OAuth の読み取り専用トークンで `write` コマンドを実行すると、API を呼ばずに exit 4 で終了する。

## 実行時の注意点

- **日時フラグの境界** (`--since` / `--until` / `--after` / `--before`): タイムゾーン省略時はローカルタイムゾーン、日付のみ (`YYYY-MM-DD`) はその日の `00:00:00` として解釈される (その日を含めたい上限は翌日を指定)。
- **`message list` の既定は `--limit 10`**。出力は常に古い順 (時系列) に並ぶ。取得方向は範囲指定から自動で決まり、範囲未指定または `--until` のみなら最新 (または `--until`) から古い方向へ、`--since` 指定時 (`--until` 併用時も含む) または `--unread-only` 指定時は範囲の先頭から新しい方向へ `--limit` 件を取得する。ページ送りは表示された先頭メッセージの時刻を `--until` に、末尾メッセージの時刻を `--since` に指定する (`--inclusive` は既定 false のため、通常は境界時刻のメッセージ自体は含まれない)。
- **`message list --unread-only`** は未読の最古日時以降に限定し、未読の先頭から `--limit` 件を取得して古い順に出力する (`--since` 併用時は新しい方を採用、境界を含むため `--inclusive` は無視)。未読が無いチャンネルは「未読0件」の 1 行のみ。bot トークンでは未読が生成されないため常に未読 0 件になる。
- **`message search` の表示順**: `--sort` (`created` / `updated`) と `--order` (`asc` / `desc`) で指定した順序のまま表示する (既定は `--sort created --order desc`)。
- **`message search` の絞り込み**: `--from` / `--to` はユーザー UUID または `@name` で複数指定可 (カンマ区切り・繰り返し、ユーザー名は大文字・小文字を区別しない)。`--in` のチャンネルパスも大文字・小文字を区別しない。bot 通知が多いときは `--bot=false` で人間の投稿だけに絞れる。引用元を辿るときは `--citation <uuid>` を使う。
- **トークンを出力やログに出さない**。`--manual` ログイン時は認可 URL をユーザーに渡し、エージェントがブラウザ操作や認証入力を代行しない。
