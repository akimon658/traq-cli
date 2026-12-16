# traq-cli

[traQ](https://github.com/traPtitech/traQ) の UI 上で人間が行える操作と同等のことを、AI エージェントが実行できるようにするための CLI ツールです。人間がマウスやキーボードで行っている操作を AI エージェントが外部ツールとして呼び出せる形で提供することを目的としています。

AI エージェントに traq-cli を使わせるためのスキルも [`skills/traq-cli/SKILL.md`](./skills/traq-cli/SKILL.md) に同梱しています。

## インストール

### Go

```sh
go install github.com/akimon658/traq-cli/cmd/traq@latest
```

### Nix

```sh
nix profile add github:akimon658/traq-cli
```

インストールせずに試す場合は以下でも実行できます。

```sh
nix run github:akimon658/traq-cli -- --help
```

Nix flake と Home Manager を使う場合は、本体とあわせて同梱のスキルも `~/.agents/skills/traq-cli` などに宣言的に配置できます。

```nix
# flake.nix
{
  inputs.traq-cli.url = "github:akimon658/traq-cli";
}
```

```nix
# home.nix (inputs を受け取る構成)
{ pkgs, inputs, ... }:
{
  home.packages = [
    inputs.traq-cli.packages.${pkgs.stdenv.hostPlatform.system}.default
  ];
  home.file.".agents/skills/traq-cli".source = "${inputs.traq-cli}/skills/traq-cli";
}
```

## ドキュメント

詳しくは [ドキュメント](./docs/README.md) を参照してください。

## ステータス

開発初期であり、実装されていない機能が数多くあります。仕様は予告なく変更される可能性があります。

## ライセンス

[0BSD](./LICENSE)
