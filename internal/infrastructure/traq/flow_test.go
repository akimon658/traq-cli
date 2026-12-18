package traq

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"uuid"

	"github.com/moznion/go-optional"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/akimon658/traq-cli/internal/domain/auth"
	"github.com/akimon658/traq-cli/internal/foundation/exit"
)

func TestService_LoginWithToken(t *testing.T) {
	t.Run("bot ok", func(t *testing.T) {
		t.Parallel()
		requireTraqStack(t)

		ms := auth.NewMockStore(gomock.NewController(t))
		var saved auth.Token
		ms.EXPECT().
			Save(gomock.Any()).
			DoAndReturn(func(tok auth.Token) (auth.Source, error) {
				saved = tok
				return auth.SourceKeychain, nil
			}).
			Times(1)

		svc := NewService(testTraqOrigin, "test", ms, nil)
		got, venue, err := svc.LoginWithToken(t.Context(), testBotToken)
		assert.NoError(t, err)
		assert.Equal(t, auth.SourceKeychain, venue)
		assert.Equal(t, optional.Some(auth.MethodBot), got.Method)
		assert.Equal(t, testBotToken, got.AccessToken)
		assert.Equal(t, testTraqOrigin, got.Origin)
		assert.NotEmpty(t, got.UserName)
		assert.Equal(t, saved, got)
	})

	t.Run("invalid token", func(t *testing.T) {
		t.Parallel()
		requireTraqStack(t)

		ms := auth.NewMockStore(gomock.NewController(t))
		svc := NewService(testTraqOrigin, "test", ms, nil)
		_, _, err := svc.LoginWithToken(t.Context(), "invalid")
		var ec *exit.Error
		if assert.ErrorAs(t, err, &ec) {
			assert.Equal(t, exit.General, ec.Code)
		}
		assert.ErrorContains(t, err, "the token was rejected")
	})
}

func TestService_Logout(t *testing.T) {
	t.Run("token login and logout", func(t *testing.T) {
		t.Parallel()
		requireTraqStack(t)

		ms := auth.NewMockStore(gomock.NewController(t))
		var saved auth.Token
		gomock.InOrder(
			ms.EXPECT().
				Save(gomock.Any()).
				DoAndReturn(func(tok auth.Token) (auth.Source, error) {
					saved = tok
					return auth.SourceKeychain, nil
				}).
				Times(1),
			ms.EXPECT().
				Load().
				DoAndReturn(func() (optional.Option[auth.StoredToken], error) {
					return optional.Some(auth.StoredToken{
						Token:  saved,
						Source: auth.SourceKeychain,
					}), nil
				}).
				Times(1),
			ms.EXPECT().Delete().Return(true, nil).Times(1),
			ms.EXPECT().
				Load().
				Return(optional.None[auth.StoredToken](), nil).
				Times(1),
		)
		svc := NewService(testTraqOrigin, "test", ms, nil)

		_, _, err := svc.LoginWithToken(t.Context(), testBotToken)
		require.NoError(t, err)

		_, err = svc.Logout(t.Context())
		assert.NoError(t, err)

		_, err = svc.Logout(t.Context())
		var ec *exit.Error
		if assert.ErrorAs(t, err, &ec) {
			assert.Equal(t, exit.AuthRequired, ec.Code)
		}
	})
}

func TestService_Status(t *testing.T) {
	t.Run("bot via environment", func(t *testing.T) {
		t.Parallel()
		requireTraqStack(t)

		svc := NewService(testTraqOrigin, "test", nil, nil)
		st, err := svc.Status(t.Context(), "", testBotToken)
		if assert.NoError(t, err) {
			assert.Equal(t, auth.SourceEnv, st.Source)
			assert.NoError(t, st.VerifyErr)
			if assert.NotNil(t, st.Me) {
				assert.True(t, st.Me.Bot)
				assert.Equal(t, st.Me.Id, st.Token.UserID)
			}
		}
	})

	t.Run("invalid token verify error", func(t *testing.T) {
		t.Parallel()
		requireTraqStack(t)

		svc := NewService(testTraqOrigin, "test", nil, nil)
		st, err := svc.Status(t.Context(), "invalid", "")
		assert.NoError(t, err, "Status returns VerifyErr instead of error for bad tokens")
		assert.Error(t, st.VerifyErr)
	})
}

func TestClient_GetFile(t *testing.T) {
	t.Run("meta and body roundtrip", func(t *testing.T) {
		t.Parallel()
		requireTraqStack(t)

		content := []byte("hello traq-cli file download\n")
		src := filepath.Join(t.TempDir(), "upload.txt")
		require.NoError(t, os.WriteFile(src, content, 0o600))
		f, err := os.Open(src)
		require.NoError(t, err)
		defer func() { _ = f.Close() }()

		info, _, err := traqClient(testTraqOrigin, optional.None[*http.Cookie]()).
			FileAPI.PostFile(TokenContext(t.Context(), testBotToken)).
			ChannelId(testGeneralChannelID(t)).
			File(f).
			Execute()
		require.NoError(t, err, "failed to upload a test file")

		fileID := uuid.MustParse(info.Id)
		c := testBotClient(t)
		meta, err := c.GetFileMeta(t.Context(), fileID)
		if assert.NoError(t, err) && assert.NotNil(t, meta) {
			assert.Equal(t, info.Id, meta.Id)
		}

		tmp, err := c.GetFile(t.Context(), fileID)
		if assert.NoError(t, err) && assert.NotNil(t, tmp) {
			defer func() {
				_ = tmp.Close()
				_ = os.Remove(tmp.Name())
			}()
			got, err := os.ReadFile(tmp.Name())
			if assert.NoError(t, err) {
				assert.Equal(t, content, got)
			}
		}
	})
}

func TestService_FinishLogin(t *testing.T) {
	t.Parallel()

	meJSON := `{
		"id": "11111111-1111-1111-1111-111111111111",
		"bio": "",
		"groups": [],
		"tags": [],
		"updatedAt": "2026-10-17T10:00:00Z",
		"lastOnline": null,
		"twitterId": "",
		"name": "traq",
		"displayName": "traq",
		"iconFileId": "00000000-0000-0000-0000-000000000000",
		"bot": false,
		"state": 1,
		"permissions": [],
		"homeChannel": null
	}`
	newServer := func(t *testing.T, tokenBody map[string]any) *httptest.Server {
		t.Helper()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case tokenPath:
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(tokenBody)
			case "/api/v3/users/me":
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(meJSON))
			default:
				http.NotFound(w, r)
			}
		}))
		t.Cleanup(srv.Close)
		return srv
	}

	t.Run("unknown scope returns error", func(t *testing.T) {
		t.Parallel()
		srv := newServer(t, map[string]any{
			"access_token":  "new-access",
			"refresh_token": "new-refresh",
			"expires_in":    3600,
			"scope":         "read manage_bot",
		})
		ms := auth.NewMockStore(gomock.NewController(t))
		svc := NewService(srv.URL, "client", ms, nil)
		got, venue, err := svc.FinishLogin(t.Context(), FinishRequest{
			Code:           "code",
			RedirectURI:    "http://127.0.0.1/callback",
			Verifier:       "verifier",
			FallbackScopes: []auth.Scope{auth.ScopeRead, auth.ScopeWrite},
		})
		assert.Equal(t, auth.Token{}, got)
		assert.Zero(t, venue, "venue should be zero on error")
		var ec *exit.Error
		if assert.ErrorAs(t, err, &ec) {
			assert.Equal(t, exit.General, ec.Code)
		}
		assert.ErrorContains(t, err, "unsupported scope: manage_bot")
	})

	t.Run("uses response scopes", func(t *testing.T) {
		t.Parallel()
		srv := newServer(t, map[string]any{
			"access_token":  "new-access",
			"refresh_token": "new-refresh",
			"expires_in":    3600,
			"scope":         "read write",
		})
		ms := auth.NewMockStore(gomock.NewController(t))
		var saved auth.Token
		ms.EXPECT().
			Save(gomock.Any()).
			DoAndReturn(func(tok auth.Token) (auth.Source, error) {
				saved = tok
				return auth.SourceKeychain, nil
			}).
			Times(1)
		svc := NewService(srv.URL, "client", ms, nil)
		got, venue, err := svc.FinishLogin(t.Context(), FinishRequest{
			Code:           "code",
			RedirectURI:    "http://127.0.0.1/callback",
			Verifier:       "verifier",
			FallbackScopes: []auth.Scope{auth.ScopeRead},
		})
		if assert.NoError(t, err) {
			assert.Equal(t, auth.SourceKeychain, venue)
			assert.Equal(t, optional.Some(auth.MethodOAuth), got.Method)
			assert.Equal(t, "new-refresh", got.RefreshToken)
			assert.Equal(t, []auth.Scope{auth.ScopeRead, auth.ScopeWrite}, got.Scope)
			assert.Equal(t, []auth.Scope{auth.ScopeRead, auth.ScopeWrite}, saved.Scope)
		}
	})

	t.Run("falls back to requested scopes", func(t *testing.T) {
		t.Parallel()
		srv := newServer(t, map[string]any{
			"access_token":  "new-access",
			"refresh_token": "new-refresh",
			"expires_in":    3600,
		})
		ms := auth.NewMockStore(gomock.NewController(t))
		var saved auth.Token
		ms.EXPECT().
			Save(gomock.Any()).
			DoAndReturn(func(tok auth.Token) (auth.Source, error) {
				saved = tok
				return auth.SourceKeychain, nil
			}).
			Times(1)
		svc := NewService(srv.URL, "client", ms, nil)
		got, venue, err := svc.FinishLogin(t.Context(), FinishRequest{
			Code:           "code",
			RedirectURI:    "http://127.0.0.1/callback",
			Verifier:       "verifier",
			FallbackScopes: []auth.Scope{auth.ScopeRead, auth.ScopeWrite},
		})
		if assert.NoError(t, err) {
			assert.Equal(t, auth.SourceKeychain, venue)
			assert.Equal(t, []auth.Scope{auth.ScopeRead, auth.ScopeWrite}, got.Scope)
			assert.Equal(t, []auth.Scope{auth.ScopeRead, auth.ScopeWrite}, saved.Scope)
		}
	})
}
