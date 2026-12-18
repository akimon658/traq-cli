package auth

import (
	"fmt"
	"strings"
)

// Scope は OAuth2 スコープを表す。
type Scope int

const (
	ScopeRead Scope = iota + 1
	ScopeWrite
)

// String はスコープの表示用文字列を返す。
func (s Scope) String() string {
	switch s {
	case ScopeRead:
		return "read"
	case ScopeWrite:
		return "write"
	default:
		return ""
	}
}

// MarshalText はスコープをテキストに変換する。
func (s Scope) MarshalText() ([]byte, error) {
	switch s {
	case ScopeRead, ScopeWrite:
		return []byte(s.String()), nil
	default:
		return nil, fmt.Errorf("invalid scope: %d", s)
	}
}

// UnmarshalText はテキストをスコープに変換する。
func (s *Scope) UnmarshalText(text []byte) error {
	switch string(text) {
	case ScopeRead.String():
		*s = ScopeRead
	case ScopeWrite.String():
		*s = ScopeWrite
	default:
		return fmt.Errorf(
			"unsupported scope: %s (supported: %s, %s)",
			string(text),
			ScopeRead,
			ScopeWrite,
		)
	}
	return nil
}

// ParseScopes は空白・カンマ・タブ区切りのスコープ文字列をパースする。
func ParseScopes(s string) ([]Scope, error) {
	fields := strings.FieldsFunc(s, func(r rune) bool {
		return r == ' ' || r == ',' || r == '\t'
	})
	var out []Scope
	for _, f := range fields {
		f = strings.TrimSpace(f)
		if f == "" {
			continue
		}
		var scope Scope
		if err := scope.UnmarshalText([]byte(f)); err != nil {
			return nil, err
		}
		out = append(out, scope)
	}
	return out, nil
}

// NormalizeScopes は write が含まれていれば read,write を、それ以外は read を返す。
func NormalizeScopes(scopes []Scope) []Scope {
	if ContainsScope(scopes, ScopeWrite) {
		return []Scope{ScopeRead, ScopeWrite}
	}
	return []Scope{ScopeRead}
}

// FormatScopes はスコープ一覧を指定区切りで連結する。
func FormatScopes(scopes []Scope, sep string) string {
	parts := make([]string, len(scopes))
	for i, s := range scopes {
		parts[i] = s.String()
	}
	return strings.Join(parts, sep)
}
