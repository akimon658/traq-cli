package message

import (
	"context"
	"strings"

	"github.com/moznion/go-optional"

	"github.com/akimon658/traq-cli/internal/domain/traq"
	"github.com/akimon658/traq-cli/internal/foundation/exit"
)

const (
	DefaultSearchLimit = 10
	MaxSearchLimit     = 100
	MaxSearchOffset    = 9900
	DefaultSearchSort  = "created"
	DefaultSearchOrder = "desc"
)

// Search はメッセージを検索する。
func (s *Service) Search(
	ctx context.Context,
	word string,
	opts SearchOptions,
) (SearchResult, error) {
	if err := ValidateSearchOptions(word, opts); err != nil {
		return SearchResult{}, err
	}

	q := traq.SearchQuery{
		After:          opts.After,
		Before:         opts.Before,
		Bot:            opts.Bot,
		HasURL:         opts.HasURL,
		HasAttachments: opts.HasAttachments,
		HasImage:       opts.HasImage,
		HasVideo:       opts.HasVideo,
		HasAudio:       opts.HasAudio,
		Limit:          int32(opts.Limit),
		Offset:         int32(opts.Offset),
		Sort:           apiSort(opts.Sort, opts.Order),
	}
	if word != "" {
		q.Word = optional.Some(word)
	}
	if opts.In != "" {
		channelID, err := s.api.ResolveChannelID(ctx, opts.In)
		if err != nil {
			return SearchResult{}, err
		}
		q.In = optional.Some(channelID)
	}
	if from := CleanUserInputs(opts.From); len(from) > 0 {
		ids, err := s.api.ResolveUserIDs(ctx, from)
		if err != nil {
			return SearchResult{}, exit.Usagef("invalid --from: %v", err)
		}
		q.From = optional.Some(ids)
	}
	if to := CleanUserInputs(opts.To); len(to) > 0 {
		ids, err := s.api.ResolveUserIDs(ctx, to)
		if err != nil {
			return SearchResult{}, exit.Usagef("invalid --to: %v", err)
		}
		q.To = optional.Some(ids)
	}
	if opts.Citation != "" {
		q.Citation = optional.Some(opts.Citation)
	}

	result, err := s.api.SearchMessages(ctx, q)
	if err != nil {
		return SearchResult{}, err
	}

	return SearchResult{
		Label:     SearchLabel(word, opts.In),
		Limit:     opts.Limit,
		Offset:    opts.Offset,
		Sort:      opts.Sort,
		Order:     opts.Order,
		TotalHits: result.TotalHits,
		Msgs:      result.Hits,
	}, nil
}

// apiSort は ValidateSearchOptions で検証済みの --sort / --order を traQ API の sort 文字列へ変換する。
// traQ は "-" 接頭辞を古い順 (昇順)、なしを新しい順 (降順) として解釈する。
func apiSort(sort, order string) string {
	prefix := ""
	if order == "asc" {
		prefix = "-"
	}
	if sort == "updated" {
		return prefix + "updatedAt"
	}
	return prefix + "createdAt"
}

// CleanUserInputs は StringSlice の空要素を取り除く。
func CleanUserInputs(inputs []string) []string {
	out := make([]string, 0, len(inputs))
	for _, str := range inputs {
		str = strings.TrimSpace(str)
		if str != "" {
			out = append(out, str)
		}
	}
	return out
}
