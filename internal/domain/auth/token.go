package auth

import (
	"fmt"
	"time"

	"github.com/moznion/go-optional"
)

// Method はトークンの認証方式を表す。
type Method int

const (
	MethodBot Method = iota
	MethodOAuth
)

// String は認証方式の表示用文字列を返す。
func (m Method) String() string {
	switch m {
	case MethodBot:
		return "bot"
	case MethodOAuth:
		return "oauth"
	default:
		return ""
	}
}

// MarshalText は認証方式をテキストに変換する。
func (m Method) MarshalText() ([]byte, error) {
	switch m {
	case MethodBot:
		return []byte(MethodBot.String()), nil
	case MethodOAuth:
		return []byte(MethodOAuth.String()), nil
	default:
		return nil, fmt.Errorf("invalid method: %d", m)
	}
}

// UnmarshalText はテキストを認証方式に変換する。
func (m *Method) UnmarshalText(text []byte) error {
	switch string(text) {
	case MethodBot.String():
		*m = MethodBot
	case MethodOAuth.String():
		*m = MethodOAuth
	default:
		return fmt.Errorf(
			"unsupported method: %s (supported: %s, %s)",
			string(text),
			MethodBot,
			MethodOAuth,
		)
	}
	return nil
}

// Source はトークンの出所を表す。
type Source int

const (
	SourceFlag Source = iota + 1
	SourceEnv
	SourceKeychain
	SourceFile
)

// String はトークン出所の表示用文字列を返す。
func (s Source) String() string {
	switch s {
	case SourceFlag:
		return "flag"
	case SourceEnv:
		return "environment"
	case SourceKeychain:
		return "keychain"
	case SourceFile:
		return "file"
	default:
		return ""
	}
}

type Token struct {
	Method       optional.Option[Method] `json:"method,omitempty"`
	AccessToken  string                  `json:"accessToken"`
	RefreshToken string                  `json:"refreshToken,omitempty"`
	Scope        []Scope                 `json:"scope,omitempty"`
	Origin       string                  `json:"origin,omitempty"`
	UserID       string                  `json:"userId,omitempty"`
	UserName     string                  `json:"userName,omitempty"`
	UserBot      bool                    `json:"userBot,omitempty"`
	IssuedAt     time.Time               `json:"issuedAt,omitempty"`
	ExpiresAt    time.Time               `json:"expiresAt,omitempty"`
}

func (t *Token) LacksScope(scope Scope) bool {
	m, err := t.Method.Take()
	if err != nil || m != MethodOAuth || len(t.Scope) == 0 {
		return false
	}
	return !ContainsScope(t.Scope, scope)
}

func (t *Token) Expired() bool {
	return !t.ExpiresAt.IsZero() && t.ExpiresAt.Before(time.Now())
}

// OriginOr はトークンに記録された Origin を優先し、無ければ fallback を返す。
func (t *Token) OriginOr(fallback string) string {
	if t == nil || t.Origin == "" {
		return fallback
	}
	return t.Origin
}

func ContainsScope(scopes []Scope, scope Scope) bool {
	for _, s := range scopes {
		if s == scope {
			return true
		}
	}
	return false
}
