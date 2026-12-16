package channel

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"uuid"

	gotraq "github.com/traPtitech/go-traq"

	"github.com/akimon658/traq-cli/internal/foundation/exit"
)

// ListOptions はチャンネル一覧取得の条件を束ねる。
type ListOptions struct {
	// Target は起点チャンネル (UUID または "#a/b" 形式パス)。
	// 空・"#"・"/"・"#/" はルート (トップレベル) を指す。
	Target string
	// Expand は起点配下の全子孫を再帰的に列挙するかどうか。
	Expand bool
	// IncludeArchived はアーカイブ済みチャンネルを含めるかどうか。
	IncludeArchived bool
}

// ListItem は一覧表示用のチャンネル1件分。
type ListItem struct {
	ID string
	// Path は "#a/b" 形式のフルパス。
	Path string
}

// List は公開チャンネルの直接の子 (既定) または全子孫 (--expand) を
// 深さ優先・兄弟名順で返す。起点自体は含めない。
// アーカイブ済みは既定で除外し、--expand 時はその配下ごと刈り込む。
func (s *Service) List(
	ctx context.Context,
	opts ListOptions,
) ([]ListItem, error) {
	list, err := s.api.GetChannels(ctx, false)
	if err != nil {
		return nil, err
	}
	var publics []gotraq.Channel
	if list != nil {
		publics = list.Public
	}
	byID := make(map[string]gotraq.Channel, len(publics))
	for _, ch := range publics {
		byID[ch.Id] = ch
	}
	paths := buildFullPaths(byID)
	children := buildChildrenMap(byID)

	items := []ListItem{}
	visited := make(map[string]struct{}, len(byID))
	var walk func(ch gotraq.Channel)
	walk = func(ch gotraq.Channel) {
		if _, dup := visited[ch.Id]; dup {
			return
		}
		visited[ch.Id] = struct{}{}
		if !opts.IncludeArchived && ch.Archived {
			return
		}
		path, ok := paths[ch.Id]
		if !ok {
			return
		}
		items = append(items, ListItem{ID: ch.Id, Path: "#" + path})
		if opts.Expand {
			for _, child := range children[ch.Id] {
				walk(child)
			}
		}
	}

	if isRootTarget(opts.Target) {
		for _, root := range rootChannels(byID) {
			walk(root)
		}
		return items, nil
	}
	targetID, err := resolveListTarget(byID, paths, opts.Target)
	if err != nil {
		return nil, err
	}
	if !opts.IncludeArchived && byID[targetID].Archived {
		return items, nil
	}
	visited[targetID] = struct{}{}
	for _, child := range children[targetID] {
		walk(child)
	}
	return items, nil
}

// isRootTarget は起点指定がルート (トップレベル) を指すかどうかを返す。
func isRootTarget(target string) bool {
	switch target {
	case "", "#", "/", "#/":
		return true
	default:
		return false
	}
}

// resolveListTarget は起点指定を公開チャンネル ID に解決する。
// UUID は大小無視で照合し、パスは "#" の有無・末尾 "/" の有無・大小を無視する。
// 見つからなければ終了コード1のエラーを返す。
func resolveListTarget(
	byID map[string]gotraq.Channel,
	paths map[string]string,
	target string,
) (string, error) {
	if parsed, err := uuid.Parse(target); err == nil {
		want := parsed.String()
		ids := make([]string, 0, len(byID))
		for id := range byID {
			ids = append(ids, id)
		}
		slices.Sort(ids)
		for _, id := range ids {
			if strings.EqualFold(id, want) {
				return id, nil
			}
		}
		return "", exit.Generalf("channel not found: %s", target)
	}
	path := strings.TrimPrefix(target, "#")
	path = strings.TrimSuffix(path, "/")
	if path == "" {
		return "", exit.Generalf("channel not found: %s", target)
	}
	ids := make([]string, 0, len(paths))
	for id := range paths {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	for _, id := range ids {
		if strings.EqualFold(paths[id], path) {
			return id, nil
		}
	}
	return "", exit.Generalf("channel not found: %s", target)
}

// parentIDOf は親チャンネル ID を返す。ルートなら空文字。
func parentIDOf(ch gotraq.Channel) string {
	if p := ch.ParentId.Get(); p != nil {
		return *p
	}
	return ""
}

// buildFullPaths は ID から素パス ("a/b" 形式、# なし) へのマップを作る。
// 循環・孤児 (親欠損) は除外する。
func buildFullPaths(byID map[string]gotraq.Channel) map[string]string {
	out := make(map[string]string, len(byID))
	for id := range byID {
		seen := map[string]struct{}{id: {}}
		var segs []string
		cur := id
		for {
			ch, ok := byID[cur]
			if !ok {
				break
			}
			segs = append([]string{ch.Name}, segs...)
			next := parentIDOf(ch)
			if next == "" {
				break
			}
			if _, dup := seen[next]; dup {
				segs = nil
				break
			}
			if _, ok := byID[next]; !ok {
				segs = nil
				break
			}
			seen[next] = struct{}{}
			cur = next
		}
		if segs == nil {
			continue
		}
		out[id] = strings.Join(segs, "/")
	}
	return out
}

// buildChildrenMap は親 ID から子の配列 (兄弟名順) へのマップを作る。
func buildChildrenMap(
	byID map[string]gotraq.Channel,
) map[string][]gotraq.Channel {
	children := make(map[string][]gotraq.Channel, len(byID))
	for _, ch := range byID {
		if parent := parentIDOf(ch); parent != "" {
			if _, ok := byID[parent]; ok {
				children[parent] = append(children[parent], ch)
			}
		}
	}
	for id := range children {
		sortChannels(children[id])
	}
	return children
}

// rootChannels はトップレベル (親なし) チャンネルを兄弟名順で返す。
func rootChannels(byID map[string]gotraq.Channel) []gotraq.Channel {
	var roots []gotraq.Channel
	for _, ch := range byID {
		if parentIDOf(ch) == "" {
			roots = append(roots, ch)
		}
	}
	sortChannels(roots)
	return roots
}

// sortChannels は兄弟を名前の大小無視順、同値は厳密名順、次に ID 順で並べる。
func sortChannels(chs []gotraq.Channel) {
	slices.SortFunc(chs, func(a, b gotraq.Channel) int {
		if c := cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)); c != 0 {
			return c
		}
		if c := strings.Compare(a.Name, b.Name); c != 0 {
			return c
		}
		return strings.Compare(a.Id, b.Id)
	})
}
