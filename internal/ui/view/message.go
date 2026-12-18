package view

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"time"
	"uuid"

	"github.com/moznion/go-optional"
	"github.com/traPtitech/go-traq"

	itraq "github.com/akimon658/traq-cli/internal/domain/traq"
	"github.com/akimon658/traq-cli/internal/foundation/text"
)

// MessageRenderer はメッセージ表示に必要な遅延解決を束ねる。
// Client と Parser はコンストラクタで固定し、要求ごとの値はメソッド引数で受ける。
// ユーザー・スタンプ・引用・添付の解決失敗はIDフォールバック表示に倒し、全体エラーにしない。
// 本文の解析失敗はエラーを返し、呼び出し元で終了コード1に倒す。
type MessageRenderer struct {
	client itraq.Client
	loc    *time.Location
	origin string
	parser text.Parser
}

// NewMessageRenderer はメッセージ表示器を作る。
// loc が nil なら time.Local、origin は client.Origin() を正典とする。
// parser はメッセージ本文の解析器で、nil は不可。
func NewMessageRenderer(
	client itraq.Client,
	loc *time.Location,
	parser text.Parser,
) *MessageRenderer {
	if loc == nil {
		loc = time.Local
	}
	var origin string
	if client != nil {
		origin = client.Origin()
	}
	return &MessageRenderer{client: client, loc: loc, origin: origin, parser: parser}
}

// Close は保持するパーサを解放する。
func (r *MessageRenderer) Close(ctx context.Context) error {
	if r == nil || r.parser == nil {
		return nil
	}
	return r.parser.Close(ctx)
}

// MessageList はメッセージ表示に必要な情報をまとめた DTO。
// list / search で共有する。ListViewParams.Build() 等経由での構築を推奨する。
type MessageList struct {
	Label  string
	Limit  int
	Offset int
	Order  itraq.Order
	Msgs   []traq.Message
	Unread optional.Option[traq.UnreadChannel]
	// UnreadOnly が true なら未読メッセージのみを表示するモード。
	// Unread が None のときは未読0件として出力する。
	UnreadOnly bool
	// TotalHits が Some なら検索結果として表示する。
	TotalHits optional.Option[int64]
	Sort      itraq.SearchSort
}

// ListViewParams は list / unread-only 表示用の入力。
type ListViewParams struct {
	Label      string
	Limit      int
	Offset     int
	Order      itraq.Order
	Msgs       []traq.Message
	Unread     optional.Option[traq.UnreadChannel]
	UnreadOnly bool
}

// SearchViewParams は search 表示用の入力。
type SearchViewParams struct {
	Label     string
	Limit     int
	Offset    int
	Sort      itraq.SearchSort
	Order     itraq.Order
	TotalHits int64
	Msgs      []traq.Message
}

// SingleViewParams は send の1件表示用の入力。
type SingleViewParams struct {
	Msg traq.Message
}

// GetViewParams は get の1件表示用の入力。先頭に投稿先チャンネルのラベル行を出す。
type GetViewParams struct {
	Label string
	Msg   traq.Message
}

// Build は ListViewParams から MessageList を作る。
func (p ListViewParams) Build() MessageList {
	return MessageList{
		Label: p.Label, Limit: p.Limit, Offset: p.Offset, Order: p.Order,
		Msgs: p.Msgs, Unread: p.Unread, UnreadOnly: p.UnreadOnly,
	}
}

// Build は SearchViewParams から MessageList を作る。
func (p SearchViewParams) Build() MessageList {
	return MessageList{
		Label: p.Label, Limit: p.Limit, Offset: p.Offset, Sort: p.Sort, Order: p.Order,
		TotalHits: optional.Some(p.TotalHits),
		Msgs:      p.Msgs,
	}
}

// WriteMessageList はメッセージ一覧を可読性の高いテキストで出力する。
// 取得順 (order) に関わらず、表示は常に時系列 (古い順) に並べる。
func (r *MessageRenderer) WriteMessageList(
	ctx context.Context,
	w io.Writer,
	ml MessageList,
) error {
	msgs := make([]traq.Message, len(ml.Msgs))
	copy(msgs, ml.Msgs)
	sort.SliceStable(msgs, func(i, j int) bool {
		if !msgs[i].CreatedAt.Equal(msgs[j].CreatedAt) {
			return msgs[i].CreatedAt.Before(msgs[j].CreatedAt)
		}
		return msgs[i].Id < msgs[j].Id
	})

	if total, err := ml.TotalHits.Take(); err == nil {
		if _, err := fmt.Fprintf(
			w, "%s (全%d件中 %d件 limit=%d offset=%d sort=%s order=%s)\n\n",
			ml.Label, total, len(msgs), ml.Limit, ml.Offset, ml.Sort, ml.Order,
		); err != nil {
			return err
		}
	} else if ml.UnreadOnly {
		if unread, uerr := ml.Unread.Take(); uerr == nil {
			if _, err := fmt.Fprintf(
				w, "%s (未読%d件中 %d件 limit=%d offset=%d order=%s)\n\n",
				ml.Label, unread.Count, len(msgs), ml.Limit, ml.Offset, ml.Order,
			); err != nil {
				return err
			}
		} else if _, err := fmt.Fprintf(w, "%s (未読0件)\n\n", ml.Label); err != nil {
			return err
		}
	} else if _, err := fmt.Fprintf(
		w, "%s (%d件 limit=%d offset=%d order=%s)\n\n",
		ml.Label, len(msgs), ml.Limit, ml.Offset, ml.Order,
	); err != nil {
		return err
	}

	unread, uerr := ml.Unread.Take()
	divider := ""
	if uerr == nil && !ml.UnreadOnly {
		divider = UnreadDivider(unread)
	}
	dividerAt := -1
	if divider != "" {
		for i, m := range msgs {
			if m.Id == unread.OldestMessageId {
				dividerAt = i
				break
			}
		}
	}

	var blocks []string
	for i, msg := range msgs {
		if i == dividerAt {
			blocks = append(blocks, divider)
		}
		block, err := r.formatMessage(ctx, msg)
		if err != nil {
			return err
		}
		blocks = append(blocks, block)
	}
	// 未読はあるが、その先頭がこのページに含まれない場合は注記だけ出す。
	if divider != "" && dividerAt < 0 {
		blocks = append(
			[]string{fmt.Sprintf("# 未読 %d 件 (このページに未読の先頭は含まれない)", unread.Count)},
			blocks...,
		)
	}
	if len(blocks) > 0 {
		if _, err := fmt.Fprintln(w, strings.Join(blocks, "\n\n")); err != nil {
			return err
		}
	}
	return nil
}

// WriteSingleMessage はメッセージ1件を list/search と同じ形式で出力する。
func (r *MessageRenderer) WriteSingleMessage(
	ctx context.Context,
	w io.Writer,
	params SingleViewParams,
) error {
	block, err := r.formatMessage(ctx, params.Msg)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(w, block)
	return err
}

// writeChannelLabel はチャンネルのラベル行だけを出力する。
func writeChannelLabel(w io.Writer, label string) error {
	_, err := fmt.Fprintln(w, label)
	return err
}

// WriteGetMessage はチャンネルラベル行の後にメッセージ1件を出力する。
func (r *MessageRenderer) WriteGetMessage(
	ctx context.Context,
	w io.Writer,
	params GetViewParams,
) error {
	if err := writeChannelLabel(w, params.Label); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(w); err != nil {
		return err
	}
	return r.WriteSingleMessage(ctx, w, SingleViewParams{Msg: params.Msg})
}

// UnreadDivider は未読境界の見出しを返す。
func UnreadDivider(u traq.UnreadChannel) string {
	if u.OldestMessageId == "" {
		return ""
	}
	label := fmt.Sprintf("ここから未読 (%d件)", u.Count)
	if u.Noticeable {
		label += " [mentionあり]"
	}
	return "----- " + label + " -----"
}

// selfInfo は自分宛メンション判定用の自IDと所属グループを返す。
// 取得失敗時は空を返し、ハイライトなしとして続行する。
func (r *MessageRenderer) selfInfo(ctx context.Context) (string, map[string]struct{}) {
	if r == nil || r.client == nil {
		return "", nil
	}
	selfID, groups, err := r.client.GetSelfIDAndGroups(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, "warning: failed to resolve self info:", err)
		return "", nil
	}
	return selfID, groups
}

// userDisplay はユーザーIDから表示用ラベルを返す。
// 解決失敗時はIDフォールバック表示に倒す。
func (r *MessageRenderer) userDisplay(ctx context.Context, id string) string {
	if r == nil || r.client == nil {
		return itraq.FormatUserFallback(id)
	}
	u, err := r.client.GetUserByID(ctx, id)
	if err != nil {
		fmt.Fprintln(os.Stderr, "warning: failed to resolve user:", err)
		return itraq.FormatUserFallback(id)
	}
	return UserLabel(u)
}

// stampName はスタンプIDから名前を返す。解決失敗時はIDをそのまま返す。
func (r *MessageRenderer) stampName(ctx context.Context, id string) string {
	if r == nil || r.client == nil {
		return id
	}
	name, err := r.client.GetStampName(ctx, id)
	if err != nil {
		fmt.Fprintln(os.Stderr, "warning: failed to resolve stamp:", err)
		return id
	}
	return name
}

// parseInput は本文解析の入力を束ねる。origin は renderer の保持値を正典とする。
func (r *MessageRenderer) parseInput(
	content, selfID string,
	groups map[string]struct{},
) text.ParseInput {
	origin := ""
	if r != nil {
		origin = r.origin
	}
	return text.ParseInput{Content: content, Origin: origin, SelfID: selfID, Groups: groups}
}

// parseBody はトップレベル本文用に解析する。
func (r *MessageRenderer) parseBody(
	ctx context.Context,
	in text.ParseInput,
) (text.Parsed, error) {
	if r == nil || r.parser == nil {
		return text.Parsed{}, errors.New("view: text parser is not configured")
	}
	return r.parser.Parse(ctx, in)
}

// parseQuoteBody は引用本文 (1段目) 用に解析する。
func (r *MessageRenderer) parseQuoteBody(
	ctx context.Context,
	in text.ParseInput,
) (text.Parsed, error) {
	if r == nil || r.parser == nil {
		return text.Parsed{}, errors.New("view: text parser is not configured")
	}
	return r.parser.ParseQuote(ctx, in)
}

// bodyLines は表示用本文を行に分け、末尾の空行を取り除く。
// ライブラリの MessageText は末尾改行を保持するため、表示時に整える。
func bodyLines(body string) []string {
	lines := strings.Split(body, "\n")
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

// quoteBodyLines は引用本文用に行分けし、前後の空行を取り除く。
func quoteBodyLines(body string) []string {
	lines := strings.Split(body, "\n")
	for len(lines) > 0 && strings.TrimSpace(lines[0]) == "" {
		lines = lines[1:]
	}
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

// indentLines は空行以外に2スペースのインデントを付ける。
func indentLines(lines []string) []string {
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		if line == "" {
			out = append(out, "")
		} else {
			out = append(out, "  "+line)
		}
	}
	return out
}

// formatMessage はメッセージ1件を表示用ブロックに整形する。
// 解決失敗はフォールバック表示に倒すため、本文解析以外の失敗ではエラーを返さない。
// 本文解析の失敗はエラーを返す。
func (r *MessageRenderer) formatMessage(
	ctx context.Context,
	msg traq.Message,
) (string, error) {
	loc := time.Local
	if r != nil && r.loc != nil {
		loc = r.loc
	}
	header := fmt.Sprintf(
		"%s %s id:%s",
		msg.CreatedAt.In(loc).Format(time.RFC3339),
		r.userDisplay(ctx, msg.UserId),
		msg.Id,
	)
	if !msg.UpdatedAt.Equal(msg.CreatedAt) {
		header += " [edited]"
	}
	if msg.Pinned {
		header += " [pinned]"
	}

	selfID, groups := r.selfInfo(ctx)
	parsed, err := r.parseBody(ctx, r.parseInput(msg.Content, selfID, groups))
	if err != nil {
		return "", err
	}
	if parsed.SelfMentioned {
		header += " [to you]"
	}

	lines := []string{header}
	lines = append(lines, indentLines(bodyLines(parsed.Body))...)
	for _, qid := range parsed.QuoteIDs {
		quote, err := r.formatQuote(ctx, qid)
		if err != nil {
			return "", err
		}
		lines = append(lines, quote...)
	}
	if len(parsed.FileIDs) > 0 {
		lines = append(lines, "添付ファイル")
		for _, fid := range parsed.FileIDs {
			lines = append(lines, "  "+r.formatFile(ctx, fid))
		}
	}
	if items := r.formatStampItems(ctx, msg.Stamps); len(items) > 0 {
		lines = append(lines, "スタンプ")
		for _, it := range items {
			lines = append(lines, "  "+it)
		}
	}
	return strings.Join(lines, "\n"), nil
}

// formatQuote は引用1件分の行群を返す。取得失敗時はヘッダー1行のみ。
// 本文解析の失敗時はエラーを返す。
func (r *MessageRenderer) formatQuote(
	ctx context.Context,
	quoteID string,
) ([]string, error) {
	fallback := []string{fmt.Sprintf("引用 (取得失敗 id:%s)", quoteID)}
	if r == nil || r.client == nil {
		return fallback, nil
	}
	id, err := uuid.Parse(quoteID)
	if err != nil {
		fmt.Fprintln(os.Stderr, "warning: failed to parse quoted message id:"+quoteID+":", err)
		return fallback, nil
	}
	qm, err := r.client.GetMessage(ctx, id)
	if err != nil || qm == nil {
		if err != nil {
			fmt.Fprintln(os.Stderr, "warning: failed to resolve quoted message:", err)
		} else {
			fmt.Fprintln(
				os.Stderr,
				"warning: failed to resolve quoted message: nil message id:"+quoteID,
			)
		}
		return fallback, nil
	}
	loc := time.Local
	if r.loc != nil {
		loc = r.loc
	}
	label := r.userDisplay(ctx, qm.UserId)
	header := fmt.Sprintf(
		"引用 %s %s id:%s",
		label,
		qm.CreatedAt.In(loc).Format(time.RFC3339),
		qm.Id,
	)
	if !qm.UpdatedAt.Equal(qm.CreatedAt) {
		header += " [edited]"
	}
	lines := []string{header}
	selfID, groups := r.selfInfo(ctx)
	parsed, err := r.parseQuoteBody(ctx, r.parseInput(qm.Content, selfID, groups))
	if err != nil {
		return nil, err
	}
	return append(lines, indentLines(quoteBodyLines(parsed.Body))...), nil
}

// formatFile は添付ファイル1件の表示行を返す。取得失敗時はフォールバック表示。
func (r *MessageRenderer) formatFile(ctx context.Context, id string) string {
	fallback := fmt.Sprintf("(取得失敗 id:%s)", id)
	if r == nil || r.client == nil {
		return fallback
	}
	fileID, err := uuid.Parse(id)
	if err != nil {
		fmt.Fprintln(os.Stderr, "warning: failed to parse file id:"+id+":", err)
		return fallback
	}
	fi, err := r.client.GetFileMeta(ctx, fileID)
	if err != nil || fi == nil {
		if err != nil {
			fmt.Fprintln(os.Stderr, "warning: failed to resolve file metadata:", err)
		} else {
			fmt.Fprintln(os.Stderr, "warning: failed to resolve file metadata: nil metadata id:"+id)
		}
		return fallback
	}
	return fmt.Sprintf("%s (%s, %d bytes, id:%s)", fi.Name, fi.Mime, fi.Size, fi.Id)
}

// unknownUserName はスタンプを押したユーザーを解決できなかったときの表示。
const unknownUserName = "不明なユーザー"

// formatStampItems はスタンプを stampId で集約し、最初に押された順
// (traQ_S-UI の createStampList と同等) に ":name: ×sum @user (n), @user" の一覧で返す。
// ユーザーは押した順に並べ、名前解決の失敗は「不明なユーザー」表示に倒すため、エラーを返さない。
func (r *MessageRenderer) formatStampItems(
	ctx context.Context,
	stamps []traq.MessageStamp,
) []string {
	if len(stamps) == 0 {
		return nil
	}
	type userAggregate struct {
		userID     string
		count      int32
		createdAt  time.Time
		firstIndex int
	}
	type aggregated struct {
		stampID    string
		sum        int32
		createdAt  time.Time
		firstIndex int
		users      []*userAggregate
		userByID   map[string]*userAggregate
	}
	byID := make(map[string]*aggregated, len(stamps))
	order := make([]*aggregated, 0, len(stamps))
	for i, s := range stamps {
		a, ok := byID[s.StampId]
		if !ok {
			a = &aggregated{
				stampID:    s.StampId,
				createdAt:  s.CreatedAt,
				firstIndex: i,
				userByID:   make(map[string]*userAggregate),
			}
			byID[s.StampId] = a
			order = append(order, a)
		} else if s.CreatedAt.Before(a.createdAt) {
			a.createdAt = s.CreatedAt
		}
		a.sum += s.Count

		u, ok := a.userByID[s.UserId]
		if !ok {
			u = &userAggregate{
				userID:     s.UserId,
				createdAt:  s.CreatedAt,
				firstIndex: i,
			}
			a.userByID[s.UserId] = u
			a.users = append(a.users, u)
		} else if s.CreatedAt.Before(u.createdAt) {
			u.createdAt = s.CreatedAt
		}
		u.count += s.Count
	}
	sort.SliceStable(order, func(i, j int) bool {
		if !order[i].createdAt.Equal(order[j].createdAt) {
			return order[i].createdAt.Before(order[j].createdAt)
		}
		return order[i].firstIndex < order[j].firstIndex
	})
	parts := make([]string, 0, len(order))
	for _, a := range order {
		sort.SliceStable(a.users, func(i, j int) bool {
			if !a.users[i].createdAt.Equal(a.users[j].createdAt) {
				return a.users[i].createdAt.Before(a.users[j].createdAt)
			}
			return a.users[i].firstIndex < a.users[j].firstIndex
		})
		name := r.stampName(ctx, a.stampID)
		item := fmt.Sprintf(":%s: ×%d", name, a.sum)
		labels := make([]string, 0, len(a.users))
		for _, u := range a.users {
			label := r.stampUserName(ctx, u.userID)
			if u.count > 1 {
				label += fmt.Sprintf(" (%d)", u.count)
			}
			labels = append(labels, label)
		}
		item += " " + strings.Join(labels, ", ")
		parts = append(parts, item)
	}
	return parts
}

// stampUserName はスタンプを押したユーザーIDから "@name" 表示を返す。
// スタンプ一覧は1行に多数のユーザーが並ぶため、UserLabel の "@name (DisplayName)"
// ではなく表示名を省いた "@name" のみにして出力を簡素にする。
// 解決失敗時は「不明なユーザー」に倒し、IDはstderrの警告にのみ残す。
func (r *MessageRenderer) stampUserName(ctx context.Context, id string) string {
	if r == nil || r.client == nil {
		return unknownUserName
	}
	u, err := r.client.GetUserByID(ctx, id)
	if err != nil {
		fmt.Fprintln(os.Stderr, "warning: failed to resolve user:", err)
		return unknownUserName
	}
	if u.Name == "" {
		return unknownUserName
	}
	return "@" + u.Name
}
