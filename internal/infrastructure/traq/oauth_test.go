package traq

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/moznion/go-optional"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	gotraq "github.com/traPtitech/go-traq"
	"go.uber.org/mock/gomock"

	"github.com/akimon658/traq-cli/internal/domain/auth"
)

// noRedirectClient はリダイレクトを追従しない HTTP クライアント。
var noRedirectClient = &http.Client{
	CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

type noRedirectRequest struct {
	method string
	url    string
	sess   *http.Cookie
	form   url.Values
}

func requestNoRedirect(
	t *testing.T,
	req noRedirectRequest,
) (*http.Response, string, error) {
	t.Helper()
	var body io.Reader
	if req.form != nil {
		body = strings.NewReader(req.form.Encode())
	}
	httpReq, err := http.NewRequestWithContext(t.Context(), req.method, req.url, body)
	if err != nil {
		return nil, "", err
	}
	if req.form != nil {
		httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if req.sess != nil {
		httpReq.AddCookie(req.sess)
	}
	resp, err := noRedirectClient.Do(httpReq)
	if err != nil {
		return nil, "", err
	}
	raw, err := io.ReadAll(resp.Body)
	closeErr := resp.Body.Close()
	if err != nil {
		return nil, "", err
	}
	if closeErr != nil {
		return nil, "", closeErr
	}
	return resp, string(raw), nil
}

// prepareOAuth は管理者セッションで OAuth2 公開クライアントを登録して client ID を返す。
func prepareOAuth(t *testing.T) (clientID string, sess *http.Cookie) {
	t.Helper()
	sess, err := adminSession(testTraqOrigin)
	require.NoError(t, err, "failed to login as the admin user")
	created, _, err := traqClient(testTraqOrigin, optional.Some(sess)).
		Oauth2API.CreateClient(t.Context()).
		PostClientRequest(gotraq.PostClientRequest{
			Name:        "cli-" + strings.ReplaceAll(uuid.New().String(), "-", "")[:27],
			Description: "traQ CLI integration test client",
			CallbackUrl: "http://127.0.0.1/callback",
			Scopes:      []gotraq.OAuth2Scope{gotraq.OAUTH2SCOPE_READ, gotraq.OAUTH2SCOPE_WRITE},
		}).
		Execute()
	require.NoError(t, err, "failed to create an OAuth client")
	require.NotEmpty(t, created.Id)
	return created.Id, sess
}

type simObservations struct {
	err             error
	consentLocation string
	code            string
	state           string
}

// browserSimFunc は認可 URL に対するブラウザ役の操作を行い、
// traq-cli のコールバックサーバーに code を届ける。
func browserSimFunc(
	t *testing.T,
	sess *http.Cookie,
	submit string,
	obs *simObservations,
) func(url string) {
	t.Helper()
	return func(authorizeURL string) {
		t.Helper()
		aURL, err := url.Parse(authorizeURL)
		var state, redirectURI string
		if err == nil {
			state = aURL.Query().Get("state")
			redirectURI = aURL.Query().Get("redirect_uri")
		}
		defer func() {
			if obs.err == nil {
				return
			}
			if redirectURI != "" {
				_, _, _ = requestNoRedirect(t, noRedirectRequest{
					method: http.MethodGet,
					url:    redirectURI,
				})
			}
		}()
		if err != nil {
			obs.err = fmt.Errorf("failed to parse the authorize URL: %w", err)
			return
		}
		if state == "" {
			obs.err = errors.New("no state in the authorize URL")
			return
		}
		if redirectURI == "" {
			obs.err = errors.New("no redirect_uri in the authorize URL")
			return
		}

		authzResp, authzBody, err := requestNoRedirect(t, noRedirectRequest{
			method: http.MethodGet,
			url:    authorizeURL,
			sess:   sess,
		})
		if err != nil {
			obs.err = fmt.Errorf("authorize request failed: %w", err)
			return
		}
		if authzResp.StatusCode != http.StatusFound {
			obs.err = fmt.Errorf(
				"authorize returned %d, expected 302: %s", authzResp.StatusCode, authzBody,
			)
			return
		}
		obs.consentLocation = authzResp.Header.Get("Location")
		assert.True(t, strings.HasPrefix(obs.consentLocation, "/consent"))

		decideResp, decideBody, err := requestNoRedirect(t, noRedirectRequest{
			method: http.MethodPost,
			url:    aURL.Scheme + "://" + aURL.Host + "/api/v3/oauth2/authorize/decide",
			sess:   sess,
			form:   url.Values{"submit": {submit}},
		})
		if err != nil {
			obs.err = fmt.Errorf("decide request failed: %w", err)
			return
		}
		if decideResp.StatusCode != http.StatusFound {
			obs.err = fmt.Errorf(
				"decide returned %d, expected 302: %s", decideResp.StatusCode, decideBody,
			)
			return
		}
		decision := decideResp.Header.Get("Location")
		dURL, err := url.Parse(decision)
		if err != nil {
			obs.err = fmt.Errorf("failed to parse the decision redirect: %w", err)
			return
		}
		if submit == "approve" {
			obs.code = dURL.Query().Get("code")
			obs.state = dURL.Query().Get("state")
			if obs.code == "" {
				obs.err = fmt.Errorf("no code in the decision redirect: %s", decision)
				return
			}
			assert.Equal(t, state, obs.state)
		}

		callbackResp, callbackBody, err := requestNoRedirect(t, noRedirectRequest{
			method: http.MethodGet,
			url:    decision,
		})
		if err != nil {
			obs.err = fmt.Errorf("callback request failed: %w", err)
			return
		}
		wantStatus := http.StatusOK
		if submit != "approve" {
			wantStatus = http.StatusBadRequest
		}
		if callbackResp.StatusCode != wantStatus {
			obs.err = fmt.Errorf(
				"callback returned %d, expected %d: %s",
				callbackResp.StatusCode, wantStatus, callbackBody,
			)
		}
	}
}

type browserLoginResult struct {
	token auth.Token
	venue auth.Source
	err   error
	sim   *simObservations
}

type browserLoginInput struct {
	sess   *http.Cookie
	scopes []auth.Scope
	submit string
}

// driveBrowserLogin は Prepare→ブラウザ役→Wait→Finish の一連を実行する。
func driveBrowserLogin(t *testing.T, svc *Service, in browserLoginInput) browserLoginResult {
	t.Helper()
	obs := &simObservations{}
	var res browserLoginResult
	res.sim = obs

	bs, err := svc.PrepareBrowserLogin(in.scopes)
	if err != nil {
		res.err = err
		return res
	}
	defer bs.Callback.Close()

	done := make(chan struct{})
	go func() {
		defer close(done)
		browserSimFunc(t, in.sess, in.submit, obs)(bs.AuthorizeURL)
	}()

	ctx, cancel := context.WithTimeout(t.Context(), LoginTimeout)
	defer cancel()
	code, err := bs.Callback.Wait(ctx)
	<-done
	if err != nil {
		res.err = err
		return res
	}
	tok, venue, err := svc.FinishLogin(t.Context(), FinishRequest{
		Code:           code,
		RedirectURI:    bs.RedirectURI,
		Verifier:       bs.PKCE.Verifier,
		FallbackScopes: bs.Scopes,
	})
	res.token, res.venue, res.err = tok, venue, err
	return res
}

func TestService_BrowserLogin(t *testing.T) {
	t.Run("read scope", func(t *testing.T) {
		t.Parallel()
		requireTraqStack(t)
		clientID, sess := prepareOAuth(t)

		ms := auth.NewMockStore(gomock.NewController(t))
		var saved auth.Token
		ms.EXPECT().
			Save(gomock.Any()).
			DoAndReturn(func(tok auth.Token) (auth.Source, error) {
				saved = tok
				return auth.SourceKeychain, nil
			}).
			Times(1)
		svc := NewService(testTraqOrigin, clientID, ms, nil)

		res := driveBrowserLogin(
			t,
			svc,
			browserLoginInput{sess: sess, scopes: []auth.Scope{auth.ScopeRead}, submit: "approve"},
		)
		require.NoError(t, res.sim.err)
		assert.NoError(t, res.err)
		assert.Equal(t, optional.Some(auth.MethodOAuth), saved.Method)
		assert.Equal(t, []auth.Scope{auth.ScopeRead}, saved.Scope)
		assert.Equal(t, "traq", saved.UserName)
		assert.False(t, saved.UserBot)
		assert.NotEmpty(t, saved.RefreshToken)
		assert.False(t, saved.ExpiresAt.IsZero())

		// read スコープでは書き込みが事前検査で弾かれる
		c := svc.WithToken(
			&ResolvedToken{Token: &saved, Source: auth.SourceKeychain},
		)
		_, err := c.PostMessage(
			t.Context(), uuid.MustParse(testGeneralChannelID(t)), "should be rejected",
		)
		assert.ErrorContains(t, err, "does not have the 'write' scope")
	})

	t.Run("write scope", func(t *testing.T) {
		t.Parallel()
		requireTraqStack(t)
		clientID, sess := prepareOAuth(t)

		ms := auth.NewMockStore(gomock.NewController(t))
		var saved auth.Token
		ms.EXPECT().
			Save(gomock.Any()).
			DoAndReturn(func(tok auth.Token) (auth.Source, error) {
				saved = tok
				return auth.SourceKeychain, nil
			}).
			Times(1)
		svc := NewService(testTraqOrigin, clientID, ms, nil)

		res := driveBrowserLogin(
			t,
			svc,
			browserLoginInput{
				sess:   sess,
				scopes: []auth.Scope{auth.ScopeRead, auth.ScopeWrite},
				submit: "approve",
			},
		)
		require.NoError(t, res.sim.err)
		assert.NoError(t, res.err)
		assert.Equal(t, []auth.Scope{auth.ScopeRead, auth.ScopeWrite}, saved.Scope)
	})

	t.Run("denied", func(t *testing.T) {
		t.Parallel()
		requireTraqStack(t)
		clientID, sess := prepareOAuth(t)

		ms := auth.NewMockStore(gomock.NewController(t))
		svc := NewService(testTraqOrigin, clientID, ms, nil)

		res := driveBrowserLogin(
			t,
			svc,
			browserLoginInput{sess: sess, scopes: []auth.Scope{auth.ScopeRead}, submit: "deny"},
		)
		require.NoError(t, res.sim.err)
		assert.ErrorContains(t, res.err, "authorization was denied (access_denied)")
	})
}

func TestService_Refresh(t *testing.T) {
	newServer := func(t *testing.T, body map[string]any) *httptest.Server {
		t.Helper()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, tokenPath, r.URL.Path)
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(body)
		}))
		t.Cleanup(srv.Close)
		return srv
	}
	prevToken := func(origin string, scopes []auth.Scope) auth.Token {
		return auth.Token{
			Method:       optional.Some(auth.MethodOAuth),
			AccessToken:  "old-access",
			RefreshToken: "old-refresh",
			Scope:        scopes,
			Origin:       origin,
		}
	}

	t.Run("updates scopes", func(t *testing.T) {
		t.Parallel()
		srv := newServer(t, map[string]any{
			"access_token":  "new-access",
			"refresh_token": "new-refresh",
			"expires_in":    3600,
			"scope":         "read write",
		})
		prev := prevToken(srv.URL, []auth.Scope{auth.ScopeRead})
		svc := NewService(srv.URL, "client", nil, nil)
		got, err := svc.Refresh(t.Context(), prev)
		if assert.NoError(t, err) {
			assert.Equal(t, "new-access", got.AccessToken)
			assert.Equal(t, "new-refresh", got.RefreshToken)
			assert.Equal(t, []auth.Scope{auth.ScopeRead, auth.ScopeWrite}, got.Scope)
		}
	})

	t.Run("unknown scope returns error", func(t *testing.T) {
		t.Parallel()
		srv := newServer(t, map[string]any{
			"access_token": "new-access",
			"scope":        "read manage_bot",
		})
		prev := prevToken(srv.URL, []auth.Scope{auth.ScopeRead})
		svc := NewService(srv.URL, "client", nil, nil)
		got, err := svc.Refresh(t.Context(), prev)
		assert.Equal(t, auth.Token{}, got)
		assert.ErrorContains(t, err, "unsupported scope: manage_bot")
	})

	t.Run("empty scope keeps previous", func(t *testing.T) {
		t.Parallel()
		srv := newServer(t, map[string]any{
			"access_token": "new-access",
		})
		prev := prevToken(srv.URL, []auth.Scope{auth.ScopeRead, auth.ScopeWrite})
		svc := NewService(srv.URL, "client", nil, nil)
		got, err := svc.Refresh(t.Context(), prev)
		if assert.NoError(t, err) {
			assert.Equal(t, []auth.Scope{auth.ScopeRead, auth.ScopeWrite}, got.Scope)
		}
	})

	t.Run("expired token", func(t *testing.T) {
		t.Parallel()
		requireTraqStack(t)
		clientID, sess := prepareOAuth(t)

		ms := auth.NewMockStore(gomock.NewController(t))
		var loggedIn, refreshed auth.Token
		gomock.InOrder(
			ms.EXPECT().
				Save(gomock.Any()).
				DoAndReturn(func(tok auth.Token) (auth.Source, error) {
					loggedIn = tok
					return auth.SourceKeychain, nil
				}).
				Times(1),
			ms.EXPECT().
				Load().
				DoAndReturn(func() (optional.Option[auth.StoredToken], error) {
					expired := loggedIn
					expired.ExpiresAt = time.Now().Add(-time.Minute)
					return optional.Some(auth.StoredToken{
						Token:  expired,
						Source: auth.SourceKeychain,
					}), nil
				}).
				Times(1),
			ms.EXPECT().
				Save(gomock.Any()).
				DoAndReturn(func(tok auth.Token) (auth.Source, error) {
					refreshed = tok
					return auth.SourceKeychain, nil
				}).
				Times(1),
		)
		svc := NewService(testTraqOrigin, clientID, ms, nil)

		res := driveBrowserLogin(
			t,
			svc,
			browserLoginInput{sess: sess, scopes: []auth.Scope{auth.ScopeRead}, submit: "approve"},
		)
		require.NoError(t, res.sim.err)
		assert.NoError(t, res.err)
		assert.NotEmpty(t, loggedIn.RefreshToken)

		// 期限切れトークンの解決で refresh が走る
		rt, err := svc.ResolveToken(t.Context(), "", "")
		if assert.NoError(t, err) && assert.NotNil(t, rt.Token) {
			assert.NotEqual(t, loggedIn.AccessToken, rt.Token.AccessToken)
		}
		assert.NotEqual(t, loggedIn.RefreshToken, refreshed.RefreshToken)
	})

	t.Run("401 then refresh", func(t *testing.T) {
		t.Parallel()
		requireTraqStack(t)
		clientID, sess := prepareOAuth(t)

		ms := auth.NewMockStore(gomock.NewController(t))
		var loggedIn auth.Token
		ms.EXPECT().
			Save(gomock.Any()).
			DoAndReturn(func(tok auth.Token) (auth.Source, error) {
				loggedIn = tok
				return auth.SourceKeychain, nil
			}).
			Times(1)
		svc := NewService(testTraqOrigin, clientID, ms, nil)

		res := driveBrowserLogin(
			t,
			svc,
			browserLoginInput{sess: sess, scopes: []auth.Scope{auth.ScopeRead}, submit: "approve"},
		)
		require.NoError(t, res.sim.err)
		assert.NoError(t, res.err)

		// アクセストークンだけを壊すと GetMe の 401 リトライで refresh される
		broken := loggedIn
		broken.AccessToken = "corrupted-" + loggedIn.AccessToken
		c := svc.WithToken(
			&ResolvedToken{Token: &broken, Source: auth.SourceKeychain},
		)
		// Save が2回目として呼ばれる
		ms.EXPECT().Save(gomock.Any()).Return(auth.SourceKeychain, nil).Times(1)
		me, err := c.GetMe(t.Context())
		if assert.NoError(t, err) && assert.NotNil(t, me) {
			assert.Equal(t, "traq", me.Name)
		}
	})
}

func TestService_ManualLogin(t *testing.T) {
	manualDecision := func(t *testing.T, sess *http.Cookie, submit, authorizeURL string) string {
		t.Helper()
		aURL, err := url.Parse(authorizeURL)
		require.NoError(t, err)
		assert.Equal(t, auth.ManualRedirectURI, aURL.Query().Get("redirect_uri"))

		authzResp, _, err := requestNoRedirect(t, noRedirectRequest{
			method: http.MethodGet,
			url:    authorizeURL,
			sess:   sess,
		})
		require.NoError(t, err)
		require.Equal(t, http.StatusFound, authzResp.StatusCode)
		decideResp, _, err := requestNoRedirect(t, noRedirectRequest{
			method: http.MethodPost,
			url:    aURL.Scheme + "://" + aURL.Host + "/api/v3/oauth2/authorize/decide",
			sess:   sess,
			form:   url.Values{"submit": {submit}},
		})
		require.NoError(t, err)
		require.Equal(t, http.StatusFound, decideResp.StatusCode)
		decision := decideResp.Header.Get("Location")
		require.NotEmpty(t, decision)
		if strings.HasPrefix(decision, "http") {
			return decision
		}
		return aURL.Scheme + "://" + aURL.Host + decision
	}

	t.Run("flow", func(t *testing.T) {
		t.Parallel()
		requireTraqStack(t)
		clientID, sess := prepareOAuth(t)

		ctrl := gomock.NewController(t)
		ms := auth.NewMockStore(ctrl)
		mp := auth.NewMockSessionStore(ctrl)
		var pending auth.ManualSession
		var saved auth.Token
		gomock.InOrder(
			mp.EXPECT().Save(gomock.Any()).DoAndReturn(func(s auth.ManualSession) (string, error) {
				pending = s
				return "/tmp/login-session.json", nil
			}).Times(1),
			mp.EXPECT().Load(gomock.Any()).DoAndReturn(
				func(time.Time) (optional.Option[auth.ManualSession], error) {
					return optional.Some(pending), nil
				},
			).Times(1),
			ms.EXPECT().
				Save(gomock.Any()).
				DoAndReturn(func(tok auth.Token) (auth.Source, error) {
					saved = tok
					return auth.SourceKeychain, nil
				}).
				Times(1),
			mp.EXPECT().Delete().Return(true, nil).Times(1),
		)

		svc := NewService(testTraqOrigin, clientID, ms, mp)
		authorizeURL, err := svc.StartManualLogin([]auth.Scope{auth.ScopeRead})
		if assert.NoError(t, err) {
			decision := manualDecision(t, sess, "approve", authorizeURL)
			got, venue, err := svc.CompleteManualLogin(t.Context(), decision)
			assert.NoError(t, err)
			assert.Equal(t, auth.SourceKeychain, venue)
			assert.Equal(t, optional.Some(auth.MethodOAuth), got.Method)
			assert.Equal(t, saved, got)
		}
	})

	t.Run("denied", func(t *testing.T) {
		t.Parallel()
		requireTraqStack(t)
		clientID, sess := prepareOAuth(t)

		ctrl := gomock.NewController(t)
		ms := auth.NewMockStore(ctrl)
		mp := auth.NewMockSessionStore(ctrl)
		gomock.InOrder(
			mp.EXPECT().Save(gomock.Any()).Return("/tmp/login-session.json", nil).Times(1),
		)

		svc := NewService(testTraqOrigin, clientID, ms, mp)
		authorizeURL, err := svc.StartManualLogin([]auth.Scope{auth.ScopeRead})
		if assert.NoError(t, err) {
			decision := manualDecision(t, sess, "deny", authorizeURL)
			// Load 前に deny が parse されるためセッションは読まれない
			_ = mp
			_, _, err := svc.CompleteManualLogin(t.Context(), decision)
			assert.ErrorContains(t, err, "authorization was denied (access_denied)")
		}
	})
}

func TestService_LogoutOAuth(t *testing.T) {
	t.Run("revokes server token", func(t *testing.T) {
		t.Parallel()
		requireTraqStack(t)
		clientID, sess := prepareOAuth(t)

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
		)
		svc := NewService(testTraqOrigin, clientID, ms, nil)

		res := driveBrowserLogin(
			t,
			svc,
			browserLoginInput{sess: sess, scopes: []auth.Scope{auth.ScopeRead}, submit: "approve"},
		)
		require.NoError(t, res.sim.err)
		assert.NoError(t, res.err)

		_, err := svc.Logout(t.Context())
		assert.NoError(t, err)

		_, resp, err := svc.VerifyToken(t.Context(), saved.AccessToken)
		if assert.Error(t, err) && assert.NotNil(t, resp) {
			assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
		}
	})
}
