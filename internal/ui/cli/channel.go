package cli

import (
	"github.com/spf13/cobra"

	"github.com/akimon658/traq-cli/internal/domain/channel"
	"github.com/akimon658/traq-cli/internal/foundation/config"
	"github.com/akimon658/traq-cli/internal/foundation/exit"
	"github.com/akimon658/traq-cli/internal/ui/view"
)

func newChannelCmd(
	newEnv func() *config.Env,
	resolve resolveFunc,
	flags *globalFlags,
) *cobra.Command {
	channelCmd := &cobra.Command{
		Use:     "channel",
		Aliases: []string{"channels"},
		Short:   "チャンネル操作サブコマンド",
	}
	channelCmd.AddCommand(
		newChannelUnreadCmd(newEnv, resolve, flags),
		newChannelListCmd(newEnv, resolve, flags),
	)
	return channelCmd
}

func newChannelListCmd(
	newEnv func() *config.Env,
	resolve resolveFunc,
	flags *globalFlags,
) *cobra.Command {
	var (
		expand          bool
		includeArchived bool
	)
	listCmd := &cobra.Command{
		Use:   "list [チャンネル]",
		Short: "チャンネル一覧を取得する",
		Long: `[チャンネル] は公開チャンネル UUID、または "#general/a/b" 形式のチャンネルパスで指定します。
"#" と末尾の "/" は省略でき、大文字・小文字を区別しません。
省略時 (または "#"・"/"・"#/" 指定時) はトップレベルのチャンネルを表示します。
指定チャンネル自体は含めず、配下のチャンネルを #a/b 形式で1行ずつ出力します (該当が無ければ何も出力しません)。
アーカイブ済みチャンネルは既定で除外され (配下も含め除外)、--include-archived で含めます。`,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.MaximumNArgs(1)(cmd, args); err != nil {
				return exit.UsageError(err)
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			e := newEnv()
			flags.apply(cmd, e)
			target := ""
			if len(args) > 0 {
				target = args[0]
			}
			api, err := resolve(cmd, e)
			if err != nil {
				return err
			}
			items, err := channel.NewService(api).List(
				cmd.Context(),
				channel.ListOptions{
					Target:          target,
					Expand:          expand,
					IncludeArchived: includeArchived,
				},
			)
			if err != nil {
				return err
			}
			return view.WriteChannelList(cmd.OutOrStdout(), items)
		},
	}
	listCmd.Flags().BoolVar(&expand, "expand", false, "配下の子孫チャンネルを再帰的に列挙する")
	listCmd.Flags().BoolVar(
		&includeArchived,
		"include-archived",
		false,
		"アーカイブ済みチャンネルを含める",
	)
	return listCmd
}

func newChannelUnreadCmd(
	newEnv func() *config.Env,
	resolve resolveFunc,
	flags *globalFlags,
) *cobra.Command {
	unreadCmd := &cobra.Command{
		Use:   "unread",
		Short: "未読チャンネル一覧を取得する",
		Long: `未読チャンネルを DM、メンション、通知オン、お気に入り、その他の順に表示します。
各グループ内は未読の更新が新しい順です。チャンネル名と未読件数を表示します。`,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.NoArgs(cmd, args); err != nil {
				return exit.UsageError(err)
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, _ []string) error {
			e := newEnv()
			flags.apply(cmd, e)
			api, err := resolve(cmd, e)
			if err != nil {
				return err
			}
			groups, err := channel.NewService(api).
				GetUnreadGroups(cmd.Context())
			if err != nil {
				return err
			}
			return view.WriteUnreadChannels(cmd.OutOrStdout(), groups)
		},
	}
	return unreadCmd
}
