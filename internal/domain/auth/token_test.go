package auth

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/moznion/go-optional"
	"github.com/stretchr/testify/assert"
)

func TestScope(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		scope Scope
		want  string
	}{
		{"read", ScopeRead, "read"},
		{"write", ScopeWrite, "write"},
		{"zero", 0, ""},
		{"out of range", Scope(99), ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, tt.scope.String())
		})
	}
}

func TestScope_MarshalText(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		scope   Scope
		want    string
		wantErr string
	}{
		{name: "read", scope: ScopeRead, want: "read"},
		{name: "write", scope: ScopeWrite, want: "write"},
		{name: "zero", scope: 0, wantErr: "invalid scope: 0"},
		{name: "out of range", scope: Scope(99), wantErr: "invalid scope: 99"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := tt.scope.MarshalText()
			if tt.wantErr != "" {
				assert.ErrorContains(t, err, tt.wantErr)
				assert.Nil(t, got)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, []byte(tt.want), got)
		})
	}
}

func TestScope_UnmarshalText(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		in      string
		want    Scope
		wantErr string
	}{
		{name: "read", in: "read", want: ScopeRead},
		{name: "write", in: "write", want: ScopeWrite},
		{
			name:    "unknown",
			in:      "manage_bot",
			wantErr: "unsupported scope: manage_bot (supported: read, write)",
		},
		{
			name:    "empty",
			in:      "",
			wantErr: "unsupported scope:  (supported: read, write)",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var got Scope
			err := got.UnmarshalText([]byte(tt.in))
			if tt.wantErr != "" {
				assert.ErrorContains(t, err, tt.wantErr)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestScopeJSON(t *testing.T) {
	t.Parallel()
	t.Run("marshal", func(t *testing.T) {
		t.Parallel()
		data, err := json.Marshal([]Scope{ScopeRead, ScopeWrite})
		assert.NoError(t, err)
		assert.JSONEq(t, `["read","write"]`, string(data))
	})

	t.Run("unmarshal", func(t *testing.T) {
		t.Parallel()
		var got []Scope
		assert.NoError(t, json.Unmarshal([]byte(`["read","write"]`), &got))
		assert.Equal(t, []Scope{ScopeRead, ScopeWrite}, got)
	})

	t.Run("unmarshal empty returns error", func(t *testing.T) {
		t.Parallel()
		var got Scope
		err := json.Unmarshal([]byte(`""`), &got)
		assert.ErrorContains(t, err, "unsupported scope:")
	})

	t.Run("unmarshal unknown returns error", func(t *testing.T) {
		t.Parallel()
		var got Scope
		err := json.Unmarshal([]byte(`"manage_bot"`), &got)
		assert.ErrorContains(t, err, "unsupported scope: manage_bot")
	})

	t.Run("marshal out of range", func(t *testing.T) {
		t.Parallel()
		_, err := json.Marshal(Scope(99))
		assert.ErrorContains(t, err, "invalid scope: 99")
	})
}

func TestParseScopes(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		in      string
		want    []Scope
		wantErr bool
	}{
		{"empty", "", nil, false},
		{"read", "read", []Scope{ScopeRead}, false},
		{"space", "read write", []Scope{ScopeRead, ScopeWrite}, false},
		{"comma", "read,write", []Scope{ScopeRead, ScopeWrite}, false},
		{"mixed", "read , write", []Scope{ScopeRead, ScopeWrite}, false},
		{"tab", "read\twrite", []Scope{ScopeRead, ScopeWrite}, false},
		{"unsupported", "read,manage_bot", nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := ParseScopes(tt.in)
			if tt.wantErr {
				assert.ErrorContains(t, err, "unsupported scope: manage_bot")
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestNormalizeScopes(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		in   []Scope
		want []Scope
	}{
		{"empty defaults to read", nil, []Scope{ScopeRead}},
		{"read only", []Scope{ScopeRead}, []Scope{ScopeRead}},
		{"write implies read", []Scope{ScopeWrite}, []Scope{ScopeRead, ScopeWrite}},
		{
			"read and write",
			[]Scope{ScopeRead, ScopeWrite},
			[]Scope{ScopeRead, ScopeWrite},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, NormalizeScopes(tt.in))
		})
	}
}

func TestFormatScopes(t *testing.T) {
	t.Parallel()
	scopes := []Scope{ScopeRead, ScopeWrite}
	assert.Equal(t, "read write", FormatScopes(scopes, " "))
	assert.Equal(t, "read,write", FormatScopes(scopes, ","))
	assert.Equal(t, "", FormatScopes(nil, ","))
}

func TestMethod(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		method Method
		want   string
	}{
		{"bot", MethodBot, "bot"},
		{"oauth", MethodOAuth, "oauth"},
		{"out of range", Method(99), ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, tt.method.String())
		})
	}
}

func TestMethod_MarshalText(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		method  Method
		want    string
		wantErr string
	}{
		{name: "bot", method: MethodBot, want: "bot"},
		{name: "oauth", method: MethodOAuth, want: "oauth"},
		{name: "out of range", method: Method(99), wantErr: "invalid method: 99"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := tt.method.MarshalText()
			if tt.wantErr != "" {
				assert.ErrorContains(t, err, tt.wantErr)
				assert.Nil(t, got)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, []byte(tt.want), got)
		})
	}
}

func TestMethod_UnmarshalText(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		in      string
		want    Method
		wantErr string
	}{
		{name: "bot", in: "bot", want: MethodBot},
		{name: "oauth", in: "oauth", want: MethodOAuth},
		{
			name:    "empty",
			in:      "",
			wantErr: "unsupported method:  (supported: bot, oauth)",
		},
		{
			name:    "unknown",
			in:      "other",
			wantErr: "unsupported method: other (supported: bot, oauth)",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var got Method
			err := got.UnmarshalText([]byte(tt.in))
			if tt.wantErr != "" {
				assert.ErrorContains(t, err, tt.wantErr)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestMethodJSON(t *testing.T) {
	t.Parallel()
	t.Run("round trip", func(t *testing.T) {
		t.Parallel()
		for _, want := range []Method{MethodBot, MethodOAuth} {
			data, err := json.Marshal(want)
			if !assert.NoError(t, err) {
				continue
			}
			var got Method
			if assert.NoError(t, json.Unmarshal(data, &got)) {
				assert.Equal(t, want, got)
			}
		}
	})

	t.Run("marshal", func(t *testing.T) {
		t.Parallel()
		data, err := json.Marshal(MethodOAuth)
		assert.NoError(t, err)
		assert.JSONEq(t, `"oauth"`, string(data))
	})

	t.Run("unmarshal", func(t *testing.T) {
		t.Parallel()
		var got Method
		assert.NoError(t, json.Unmarshal([]byte(`"bot"`), &got))
		assert.Equal(t, MethodBot, got)
	})

	t.Run("unmarshal empty", func(t *testing.T) {
		t.Parallel()
		var got Method
		assert.ErrorContains(t, json.Unmarshal([]byte(`""`), &got), "unsupported method:")
	})

	t.Run("unmarshal invalid", func(t *testing.T) {
		t.Parallel()
		var got Method
		assert.ErrorContains(
			t,
			json.Unmarshal([]byte(`"other"`), &got),
			"unsupported method: other",
		)
	})

	t.Run("marshal out of range", func(t *testing.T) {
		t.Parallel()
		_, err := json.Marshal(Method(99))
		assert.ErrorContains(t, err, "invalid method: 99")
	})
}

func TestSource(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		source Source
		want   string
	}{
		{"flag", SourceFlag, "flag"},
		{"environment", SourceEnv, "environment"},
		{"keychain", SourceKeychain, "keychain"},
		{"file", SourceFile, "file"},
		{"zero", 0, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, tt.source.String())
		})
	}
}

func TestLacksScope(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		token Token
		scope Scope
		want  bool
	}{
		{
			name: "oauth with scope",
			token: Token{
				Method:      optional.Some(MethodOAuth),
				AccessToken: "x",
				Scope:       []Scope{ScopeRead},
			},
			scope: ScopeRead,
			want:  false,
		},
		{
			name: "oauth without scope",
			token: Token{
				Method:      optional.Some(MethodOAuth),
				AccessToken: "x",
				Scope:       []Scope{ScopeRead},
			},
			scope: ScopeWrite,
			want:  true,
		},
		{
			name:  "oauth with unknown scopes",
			token: Token{Method: optional.Some(MethodOAuth), AccessToken: "x"},
			scope: ScopeWrite,
			want:  false,
		},
		{
			name:  "bot token",
			token: Token{Method: optional.Some(MethodBot), AccessToken: "x"},
			scope: ScopeWrite,
			want:  false,
		},
		{
			name:  "undetermined method",
			token: Token{AccessToken: "x", Scope: []Scope{ScopeRead}},
			scope: ScopeWrite,
			want:  false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, tt.token.LacksScope(tt.scope))
		})
	}
}

func TestTokenExpired(t *testing.T) {
	t.Parallel()
	assert.True(t, (&Token{ExpiresAt: time.Now().Add(-time.Hour)}).Expired(),
		"expired token should be expired")
	assert.False(t, (&Token{ExpiresAt: time.Now().Add(time.Hour)}).Expired(),
		"unexpired token should not be expired")
	assert.False(t, (&Token{}).Expired(),
		"token without expiry should not be expired")
}

func TestContainsScope(t *testing.T) {
	t.Parallel()
	assert.True(t, ContainsScope([]Scope{ScopeRead, ScopeWrite}, ScopeWrite),
		"should contain write")
	assert.False(t, ContainsScope([]Scope{ScopeRead}, ScopeWrite),
		"should not contain write")
}

func TestTokenJSON(t *testing.T) {
	t.Parallel()
	t.Run("round trip", func(t *testing.T) {
		t.Parallel()
		orig := Token{
			Method:      optional.Some(MethodOAuth),
			AccessToken: "token",
			Scope:       []Scope{ScopeRead, ScopeWrite},
		}
		data, err := json.Marshal(orig)
		if !assert.NoError(t, err) {
			return
		}
		assert.Contains(t, string(data), `"method":"oauth"`)
		assert.Contains(t, string(data), `"scope":["read","write"]`)

		var got Token
		if assert.NoError(t, json.Unmarshal(data, &got)) {
			assert.Equal(t, orig.Method, got.Method)
			assert.Equal(t, orig.Scope, got.Scope)
		}
	})

	t.Run("none omitted and unmarshaled as none", func(t *testing.T) {
		t.Parallel()
		orig := Token{AccessToken: "token"}
		data, err := json.Marshal(orig)
		if !assert.NoError(t, err) {
			return
		}
		assert.NotContains(t, string(data), `"method"`)

		var got Token
		if assert.NoError(t, json.Unmarshal(data, &got)) {
			assert.True(t, got.Method.IsNone())
		}
	})

	t.Run("null unmarshaled as none", func(t *testing.T) {
		t.Parallel()
		var got Token
		err := json.Unmarshal([]byte(`{"accessToken":"token","method":null}`), &got)
		if assert.NoError(t, err) {
			assert.True(t, got.Method.IsNone())
		}
	})

	t.Run("some bot round trip", func(t *testing.T) {
		t.Parallel()
		orig := Token{Method: optional.Some(MethodBot), AccessToken: "token"}
		data, err := json.Marshal(orig)
		if !assert.NoError(t, err) {
			return
		}
		assert.Contains(t, string(data), `"method":"bot"`)

		var got Token
		if assert.NoError(t, json.Unmarshal(data, &got)) {
			assert.Equal(t, orig.Method, got.Method)
		}
	})

	t.Run("some oauth from string", func(t *testing.T) {
		t.Parallel()
		var got Token
		err := json.Unmarshal([]byte(`{"accessToken":"token","method":"oauth"}`), &got)
		if assert.NoError(t, err) {
			assert.Equal(t, optional.Some(MethodOAuth), got.Method)
		}
	})

	t.Run("legacy json", func(t *testing.T) {
		t.Parallel()
		var got Token
		err := json.Unmarshal(
			[]byte(`{"method":"oauth","accessToken":"t","scope":["read"]}`),
			&got,
		)
		if assert.NoError(t, err) {
			assert.Equal(t, optional.Some(MethodOAuth), got.Method)
			assert.Equal(t, []Scope{ScopeRead}, got.Scope)
		}
	})

	t.Run("unknown scope rejected", func(t *testing.T) {
		t.Parallel()
		var got Token
		err := json.Unmarshal(
			[]byte(`{"method":"oauth","accessToken":"t","scope":["read","manage_bot"]}`),
			&got,
		)
		assert.ErrorContains(t, err, "unsupported scope: manage_bot")
	})

	t.Run("null scope element", func(t *testing.T) {
		t.Parallel()
		var got Token
		err := json.Unmarshal(
			[]byte(`{"accessToken":"t","method":"oauth","scope":[null]}`),
			&got,
		)
		if assert.NoError(t, err) {
			assert.Equal(t, []Scope{0}, got.Scope)
			assert.True(t, got.LacksScope(ScopeRead))
		}
	})
}
