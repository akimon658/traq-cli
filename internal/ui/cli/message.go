package cli

import (
	"strings"
	"uuid"

	"github.com/spf13/cobra"

	"github.com/akimon658/traq-cli/internal/domain/message"
	"github.com/akimon658/traq-cli/internal/foundation/config"
	"github.com/akimon658/traq-cli/internal/foundation/exit"
	"github.com/akimon658/traq-cli/internal/ui/view"
)

const (
	minSendArgs = 2

	defaultListLimit = 10
)

func newMessageCmd(
	newEnv func() *config.Env,
	resolve resolveFunc,
	flags *globalFlags,
) *cobra.Command {
	messageCmd := &cobra.Command{
		Use:     "message",
		Aliases: []string{"messages"},
		Short:   "メッセージ操作サブコマンド",
	}
	sendMessageCmd := &cobra.Command{
		Use:   "send <チャンネル> <本文>...",
		Short: "チャンネルにメッセージを投稿する",
		Long: `<チャンネル> はチャンネル UUID、または "#general/a/b" 形式のチャンネルパスで指定します。
"#" は省略できます。チャンネルパスは大文字・小文字を区別しません。`,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.MinimumNArgs(minSendArgs)(cmd, args); err != nil {
				return exit.UsageError(err)
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			e := newEnv()
			flags.apply(cmd, e)
			api, err := resolve(cmd, e)
			if err != nil {
				return err
			}
			res, err := message.NewService(api).Send(
				cmd.Context(), args[0], strings.Join(args[1:], " "),
			)
			if err != nil {
				return err
			}
			renderer, err := newMessageRenderer(cmd.Context(), api)
			if err != nil {
				return err
			}
			defer closeRenderer(cmd, renderer)
			return renderer.WriteSingleMessage(
				cmd.Context(), cmd.OutOrStdout(), view.SingleViewParams{Msg: res.Msg},
			)
		},
	}
	messageCmd.AddCommand(
		sendMessageCmd,
		newMessageGetCmd(newEnv, resolve, flags),
		newMessageListCmd(newEnv, resolve, flags),
		newMessageSearchCmd(newEnv, resolve, flags),
	)
	return messageCmd
}

func newMessageGetCmd(
	newEnv func() *config.Env,
	resolve resolveFunc,
	flags *globalFlags,
) *cobra.Command {
	getCmd := &cobra.Command{
		Use:   "get <message-id>",
		Short: "メッセージを1件取得する",
		Long:  `<message-id> はメッセージ UUID です。`,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.ExactArgs(1)(cmd, args); err != nil {
				return exit.UsageError(err)
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			messageID, err := uuid.Parse(args[0])
			if err != nil {
				return exit.Usagef("invalid message ID: %v", err)
			}
			e := newEnv()
			flags.apply(cmd, e)
			api, err := resolve(cmd, e)
			if err != nil {
				return err
			}
			res, err := message.NewService(api).Get(cmd.Context(), messageID)
			if err != nil {
				return err
			}
			renderer, err := newMessageRenderer(cmd.Context(), api)
			if err != nil {
				return err
			}
			defer closeRenderer(cmd, renderer)
			return renderer.WriteGetMessage(
				cmd.Context(), cmd.OutOrStdout(), view.GetViewParams{
					Label: res.ChannelLabel,
					Msg:   res.Msg,
				},
			)
		},
	}
	return getCmd
}

func newMessageListCmd(
	newEnv func() *config.Env,
	resolve resolveFunc,
	flags *globalFlags,
) *cobra.Command {
	var (
		limit      int
		since      timeFlag
		until      timeFlag
		inclusive  bool
		showUnread bool
		unreadOnly bool
	)
	listCmd := &cobra.Command{
		Use:   "list <チャンネル>",
		Short: "チャンネルのメッセージ一覧を取得する",
		Long: `<チャンネル> はチャンネル UUID、または "#general/a/b" 形式のチャンネルパスで指定します。
"#" は省略できます。チャンネルパスは大文字・小文字を区別しません。

--since / --until は RFC3339 形式のほか、タイムゾーン省略の日時 (YYYY-MM-DD[T ]HH:MM[:SS]) や
日付のみ (YYYY-MM-DD) で指定できます。タイムゾーン省略時はローカルタイムゾーン、
日付のみの場合はその日の 00:00:00 として解釈されます。

メッセージは常に古い順 (時系列) に表示されます。
取得方向は範囲指定から自動で決まります。範囲未指定または --until のみの場合は最新 (または --until)
から古い方向へ --limit 件、--since 指定時 (--until と併用した場合も含む) または --unread-only
指定時は範囲の先頭から新しい方向へ --limit 件を取得します。

ページ送りは、表示された先頭メッセージの時刻を --until に、末尾メッセージの時刻を --since に
指定します (--inclusive は既定 false のため、通常は境界時刻のメッセージ自体は含まれません)。

--unread-only を指定すると未読メッセージのみを表示します。取得範囲は未読の最古日時以降に限定され、
未読の先頭から --limit 件を取得します (--since 併用時は新しい方を採用します)。
未読の境界メッセージを含めるため、--inclusive は無視されます。
未読が無いときは「未読0件」とだけ表示して終了します。
bot トークンでは未読が生成されないため、常に未読0件になります。`,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.ExactArgs(1)(cmd, args); err != nil {
				return exit.UsageError(err)
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			e := newEnv()
			flags.apply(cmd, e)
			opts := message.ListOptions{
				Limit:      limit,
				Since:      since.opt,
				Until:      until.opt,
				Inclusive:  inclusive,
				ShowUnread: showUnread,
				UnreadOnly: unreadOnly,
			}
			if err := message.ValidateListOptions(opts); err != nil {
				return err
			}
			api, err := resolve(cmd, e)
			if err != nil {
				return err
			}
			res, err := message.NewService(api).
				List(cmd.Context(), args[0], opts)
			if err != nil {
				return err
			}
			renderer, err := newMessageRenderer(cmd.Context(), api)
			if err != nil {
				return err
			}
			defer closeRenderer(cmd, renderer)
			return renderer.WriteMessageList(
				cmd.Context(), cmd.OutOrStdout(), view.ListViewParams{
					Label:      res.Label,
					Limit:      res.Limit,
					Msgs:       res.Msgs,
					Unread:     res.Unread,
					UnreadOnly: res.UnreadOnly,
				},
			)
		},
	}
	listCmd.Flags().IntVar(&limit, "limit", defaultListLimit, "取得する件数")
	listCmd.Flags().
		Var(&since, "since", "取得する時間範囲の開始 (RFC3339 / YYYY-MM-DD[T ]HH:MM[:SS] / YYYY-MM-DD)")
	listCmd.Flags().
		Var(&until, "until", "取得する時間範囲の終了 (RFC3339 / YYYY-MM-DD[T ]HH:MM[:SS] / YYYY-MM-DD)")
	listCmd.Flags().BoolVar(&inclusive, "inclusive", false, "時間範囲の端を含めるかどうか")
	listCmd.Flags().BoolVar(&showUnread, "show-unread", true, "「ここから未読」の位置を表示する")
	listCmd.Flags().BoolVar(
		&unreadOnly,
		"unread-only",
		false,
		"未読メッセージのみ表示する (bot トークンでは常に未読0件になる)",
	)
	return listCmd
}
