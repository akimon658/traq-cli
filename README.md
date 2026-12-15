# traq-cli

[traQ](https://github.com/traPtitech/traQ) を操作するための CLI ツールです。

## インストール

```sh
go install github.com/akimon658/traq-cli/cmd/traq@latest
```

## 目的

traQ の UI 上で人間が行える操作と同等のことを、AI エージェントが実行できるようにすることを目的としています。

人間がマウスやキーボードで行っている操作を、AI エージェントが外部ツールとして呼び出せる形で提供します。人間向けの便利な UI を提供することは目標としていません。

## 設計思想

- リッチな TUI や対話的な操作は提供しません。
- 非対話 (ワンショット) での実行を基本とし、スクリプトや AI エージェントからの呼び出しで扱いやすい設計を目指します。

## 機能範囲

traQ で UI からできることと同等の操作を、段階的に提供していく予定です。

## ドキュメント

詳しくは [ドキュメント](./docs/README.md) を参照してください。

## AI エージェント向けスキル

AI エージェントに traq-cli を使わせるためのスキルを [`skills/traq-cli/SKILL.md`](./skills/traq-cli/SKILL.md) に同梱しています。Agent Skills 形式 (`SKILL.md` + `references/`) なので、対応するエージェントのスキルディレクトリに `skills/traq-cli/` を置くだけで利用できます。

## ステータス

開発初期です。仕様は予告なく変更される可能性があります。

## ライセンス

[0BSD](./LICENSE)
