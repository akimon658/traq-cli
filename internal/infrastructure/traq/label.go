package traq

import (
	"fmt"
	"strings"

	gotraq "github.com/traPtitech/go-traq"

	dtraq "github.com/akimon658/traq-cli/internal/domain/traq"
)

// fullPathMap は公開チャンネル ID から素パス ("a/b" 形式、# なし) へのマップを作る。
func fullPathMap(list *gotraq.ChannelList) map[string]string {
	byID := make(map[string]gotraq.Channel, len(list.Public))
	parent := make(map[string]string, len(list.Public))
	for _, ch := range list.Public {
		byID[ch.Id] = ch
		parent[ch.Id] = ""
		if p := ch.ParentId.Get(); p != nil {
			parent[ch.Id] = *p
		}
	}
	out := make(map[string]string, len(list.Public))
	for id := range byID {
		var segs []string
		cur := id
		for i := 0; i <= len(byID); i++ {
			ch, ok := byID[cur]
			if !ok {
				segs = nil
				break
			}
			segs = append([]string{ch.Name}, segs...)
			next := parent[cur]
			if next == "" || next == id {
				break
			}
			cur = next
		}
		if segs == nil {
			continue
		}
		out[id] = strings.Join(segs, "/")
	}
	return out
}

// BuildPathMap は公開チャンネル ID からフルパス ("#a/b" 形式) へのマップを作る。
func BuildPathMap(list *gotraq.ChannelList) map[string]string {
	full := fullPathMap(list)
	out := make(map[string]string, len(full))
	for id, p := range full {
		out[id] = "#" + p
	}
	return out
}

// FindByPath は素パス ("a/b" 形式、# の有無は問わない) からチャンネル ID を探す。
// チャンネルパスは大文字・小文字を区別しない。
func FindByPath(list *gotraq.ChannelList, path string) (string, error) {
	path = strings.TrimPrefix(path, "#")
	for id, p := range fullPathMap(list) {
		if strings.EqualFold(p, path) {
			return id, nil
		}
	}
	return "", fmt.Errorf("channel not found: %s", path)
}

// FormatChannelLabel はチャンネルIDから表示用ラベルを返す。
// 公開チャンネルは "#a/b"、DM は "@name" (ユーザー不明時は FormatUserFallback)。
// どちらにも解決できないときは channelID をそのまま返す (UUID フォールバック)。
func FormatChannelLabel(
	list *gotraq.ChannelList,
	userNames map[string]string,
	channelID string,
) string {
	if list != nil {
		if p, ok := BuildPathMap(list)[channelID]; ok {
			return p
		}
		for _, dm := range list.Dm {
			if dm.Id != channelID {
				continue
			}
			if name, ok := userNames[dm.UserId]; ok {
				return "@" + name
			}
			return dtraq.FormatUserFallback(dm.UserId)
		}
	}
	return channelID
}
