package cli

import (
	"github.com/moznion/go-optional"
	"github.com/spf13/cobra"

	"github.com/akimon658/traq-cli/internal/domain/message"
	"github.com/akimon658/traq-cli/internal/domain/traq"
	"github.com/akimon658/traq-cli/internal/foundation/config"
	"github.com/akimon658/traq-cli/internal/foundation/exit"
	"github.com/akimon658/traq-cli/internal/ui/view"
)

const defaultSearchLimit = 10

func newMessageSearchCmd(
	newEnv func() *config.Env,
	resolve resolveFunc,
	flags *globalFlags,
) *cobra.Command {
	var (
		in             string
		from           []string
		to             []string
		after          timeFlag
		before         timeFlag
		citation       uuidFlag
		bot            bool
		hasURL         bool
		hasAttachments bool
		hasImage       bool
		hasVideo       bool
		hasAudio       bool
		limit          int
		offset         int
		sort           = searchSortFlag{sort: traq.SortCreated}
		order          = orderFlag{order: traq.OrderDesc}
	)
	searchCmd := &cobra.Command{
		Use:   "search [word]",
		Short: "メッセージを検索する",
		Long: `[word] は Simple-Query-String-Syntax で解釈されます (省略可)。
例: "phrase match" +(foo|bar) -baz

--in はチャンネル UUID、または "#general/a/b" 形式のチャンネルパスで指定します ("#" は省略可、パスは大文字・小文字を区別しません)。
--from / --to はユーザー UUID、または "@name" / "name" 形式で指定します ("@" は省略可、ユーザー名は大文字・小文字を区別しません)。
--after / --before は RFC3339 形式のほか、タイムゾーン省略の日時 (YYYY-MM-DD[T ]HH:MM[:SS]) や日付のみ (YYYY-MM-DD) で指定できます (タイムゾーン省略時はローカルタイムゾーン、日付のみはその日の 00:00:00)。
真偽値フィルタ (--bot 等) は指定したときのみ有効になり、--bot=false のように明示すると偽のものだけに絞ります。

メッセージは常に古い順 (時系列) に表示されますが、取得順は --sort と --order で指定できます。
--sort は created / updated のどちらを基準にするかを指定し、--order は asc (古い順) / desc (新しい順) を指定します。
既定は --sort created --order desc (新しい順) のため、初期状態では最新の --limit 件を取得して表示します。
さらに古いメッセージは --offset を進めてください (offset は取得順が基準です)。
例: 最新10件の次に古い10件は --offset 10`,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.MaximumNArgs(1)(cmd, args); err != nil {
				return exit.UsageError(err)
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			var word string
			if len(args) > 0 {
				word = args[0]
			}
			e := newEnv()
			flags.apply(cmd, e)
			opts := message.SearchOptions{
				In:             in,
				From:           from,
				To:             to,
				After:          after.opt,
				Before:         before.opt,
				Citation:       citation.opt,
				Bot:            changedBoolFlag(cmd, "bot", bot),
				HasURL:         changedBoolFlag(cmd, "has-url", hasURL),
				HasAttachments: changedBoolFlag(cmd, "has-attachments", hasAttachments),
				HasImage:       changedBoolFlag(cmd, "has-image", hasImage),
				HasVideo:       changedBoolFlag(cmd, "has-video", hasVideo),
				HasAudio:       changedBoolFlag(cmd, "has-audio", hasAudio),
				Limit:          limit,
				Offset:         offset,
				Sort:           sort.sort,
				Order:          order.order,
			}
			if err := message.ValidateSearchOptions(word, opts); err != nil {
				return err
			}
			api, err := resolve(cmd, e)
			if err != nil {
				return err
			}
			res, err := message.NewService(api).
				Search(cmd.Context(), word, opts)
			if err != nil {
				return err
			}
			renderer, err := newMessageRenderer(cmd.Context(), api)
			if err != nil {
				return err
			}
			defer closeRenderer(cmd, renderer)
			return renderer.WriteMessageList(
				cmd.Context(), cmd.OutOrStdout(), view.SearchViewParams{
					Label:     res.Label,
					Limit:     res.Limit,
					Offset:    res.Offset,
					Sort:      res.Sort,
					Order:     res.Order,
					TotalHits: res.TotalHits,
					Msgs:      res.Msgs,
				}.Build(),
			)
		},
	}
	searchCmd.Flags().StringVar(&in, "in", "", "検索対象チャンネル (UUID または #パス)")
	searchCmd.Flags().StringSliceVar(&from, "from", nil, "投稿者 (UUID または @name、カンマ区切り・繰り返し可)")
	searchCmd.Flags().StringSliceVar(&to, "to", nil, "メンション先 (UUID または @name、カンマ区切り・繰り返し可)")
	searchCmd.Flags().
		Var(&after, "after", "投稿日時の下限 (RFC3339 / YYYY-MM-DD[T ]HH:MM[:SS] / YYYY-MM-DD)")
	searchCmd.Flags().
		Var(&before, "before", "投稿日時の上限 (RFC3339 / YYYY-MM-DD[T ]HH:MM[:SS] / YYYY-MM-DD)")
	searchCmd.Flags().Var(&citation, "citation", "引用元メッセージ UUID")
	searchCmd.Flags().BoolVar(&bot, "bot", false, "bot の投稿に絞る (false 指定で人間だけに絞る)")
	searchCmd.Flags().BoolVar(&hasURL, "has-url", false, "URL 含む投稿に絞る")
	searchCmd.Flags().BoolVar(&hasAttachments, "has-attachments", false, "添付ファイル付き投稿に絞る")
	searchCmd.Flags().BoolVar(&hasImage, "has-image", false, "画像付き投稿に絞る")
	searchCmd.Flags().BoolVar(&hasVideo, "has-video", false, "動画付き投稿に絞る")
	searchCmd.Flags().BoolVar(&hasAudio, "has-audio", false, "音声付き投稿に絞る")
	searchCmd.Flags().IntVar(&limit, "limit", defaultSearchLimit, "取得する件数 (1-100)")
	searchCmd.Flags().IntVar(&offset, "offset", 0, "読み飛ばす件数 (0-9900)")
	searchCmd.Flags().Var(&sort, "sort", "取得する基準 (`created|updated`)")
	searchCmd.Flags().Var(&order, "order", "取得する順序 (`asc|desc`)")
	return searchCmd
}

// changedBoolFlag はフラグが指定されたときのみ Some を返す。
func changedBoolFlag(cmd *cobra.Command, name string, value bool) optional.Option[bool] {
	if !cmd.Flags().Changed(name) {
		return optional.None[bool]()
	}
	return optional.Some(value)
}
