package traq

import "fmt"

// SearchSort はメッセージ検索の基準。
type SearchSort int

const (
	SortCreated SearchSort = iota
	SortUpdated
)

// String は traQ API の sort 基準名を返す。不正値は空文字。
func (s SearchSort) String() string {
	switch s {
	case SortCreated:
		return "created"
	case SortUpdated:
		return "updated"
	default:
		return ""
	}
}

// Valid は既知の検索基準かどうかを返す。
func (s SearchSort) Valid() bool {
	return s == SortCreated || s == SortUpdated
}

// MarshalText は検索基準をテキストに変換する。
func (s SearchSort) MarshalText() ([]byte, error) {
	if !s.Valid() {
		return nil, fmt.Errorf("invalid sort: %d", s)
	}
	return []byte(s.String()), nil
}

// UnmarshalText はテキストを検索基準に変換する。
func (s *SearchSort) UnmarshalText(text []byte) error {
	switch string(text) {
	case SortCreated.String():
		*s = SortCreated
	case SortUpdated.String():
		*s = SortUpdated
	default:
		return fmt.Errorf(
			"invalid sort %q (expected %q or %q)",
			string(text),
			SortCreated,
			SortUpdated,
		)
	}
	return nil
}
