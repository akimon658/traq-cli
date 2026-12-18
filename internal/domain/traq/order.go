package traq

import "fmt"

// Order はメッセージ取得順。
type Order int

const (
	OrderDesc Order = iota
	OrderAsc
)

// String は traQ API の order 文字列を返す。不正値は空文字。
func (o Order) String() string {
	switch o {
	case OrderDesc:
		return "desc"
	case OrderAsc:
		return "asc"
	default:
		return ""
	}
}

// Valid は既知の取得順かどうかを返す。
func (o Order) Valid() bool {
	return o == OrderDesc || o == OrderAsc
}

// MarshalText は取得順をテキストに変換する。
func (o Order) MarshalText() ([]byte, error) {
	if !o.Valid() {
		return nil, fmt.Errorf("invalid order: %d", o)
	}
	return []byte(o.String()), nil
}

// UnmarshalText はテキストを取得順に変換する。
func (o *Order) UnmarshalText(text []byte) error {
	switch string(text) {
	case OrderDesc.String():
		*o = OrderDesc
	case OrderAsc.String():
		*o = OrderAsc
	default:
		return fmt.Errorf(
			"invalid order %q (expected %q or %q)",
			string(text),
			OrderAsc,
			OrderDesc,
		)
	}
	return nil
}
