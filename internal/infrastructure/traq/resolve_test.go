package traq

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/akimon658/traq-cli/internal/domain/auth"
	"github.com/akimon658/traq-cli/internal/foundation/exit"
)

func TestClient_ResolveUserIDs(t *testing.T) {
	t.Parallel()
	const body = `[
		{
			"id": "11111111-1111-1111-1111-111111111111",
			"name": "Alice",
			"displayName": "Alice",
			"iconFileId": "00000000-0000-0000-0000-000000000000",
			"bot": false,
			"state": 1,
			"updatedAt": "2026-10-17T10:00:00Z"
		},
		{
			"id": "22222222-2222-2222-2222-222222222222",
			"name": "BOT_traq-cli",
			"displayName": "BOT",
			"iconFileId": "00000000-0000-0000-0000-000000000000",
			"bot": true,
			"state": 1,
			"updatedAt": "2026-10-17T10:00:00Z"
		}
	]`

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v3/users" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)

	newClient := func(t *testing.T) *ClientImpl {
		t.Helper()
		svc := NewService(srv.URL, "test", nil, nil)
		c, ok := svc.WithToken(&ResolvedToken{Token: &auth.Token{AccessToken: "token"}}).(*ClientImpl)
		require.True(t, ok, "WithToken must return *ClientImpl")
		return c
	}

	const (
		aliceIDStr       = "11111111-1111-1111-1111-111111111111"
		botIDStr         = "22222222-2222-2222-2222-222222222222"
		passthroughIDStr = "33333333-3333-3333-3333-333333333333"
	)
	aliceID := uuid.MustParse(aliceIDStr)
	botID := uuid.MustParse(botIDStr)
	passthroughID := uuid.MustParse(passthroughIDStr)

	cases := []struct {
		name  string
		input string
		want  uuid.UUID
	}{
		{name: "exact with at", input: "@Alice", want: aliceID},
		{name: "exact without at", input: "Alice", want: aliceID},
		{name: "lowercase with at", input: "@alice", want: aliceID},
		{name: "uppercase without at", input: "ALICE", want: aliceID},
		{name: "bot lowercase", input: "@bot_traq-cli", want: botID},
		{name: "uuid passthrough", input: passthroughIDStr, want: passthroughID},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ids, err := newClient(t).ResolveUserIDs(t.Context(), []string{tc.input})
			assert.NoError(t, err)
			assert.Equal(t, []uuid.UUID{tc.want}, ids)
		})
	}

	t.Run("empty user name", func(t *testing.T) {
		t.Parallel()
		_, err := newClient(t).ResolveUserIDs(t.Context(), []string{"@"})
		var ec *exit.Error
		if assert.ErrorAs(t, err, &ec) {
			assert.Equal(t, exit.Usage, ec.Code)
		}
	})

	t.Run("user not found", func(t *testing.T) {
		t.Parallel()
		_, err := newClient(t).ResolveUserIDs(t.Context(), []string{"@does-not-exist"})
		var ec *exit.Error
		if assert.ErrorAs(t, err, &ec) {
			assert.Equal(t, exit.Usage, ec.Code)
		}
	})

	t.Run("invalid server user id", func(t *testing.T) {
		t.Parallel()
		badSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/api/v3/users" {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`[{"id":"not-a-uuid","name":"Broken"}]`))
		}))
		t.Cleanup(badSrv.Close)
		svc := NewService(badSrv.URL, "test", nil, nil)
		c, ok := svc.WithToken(&ResolvedToken{Token: &auth.Token{AccessToken: "token"}}).(*ClientImpl)
		require.True(t, ok, "WithToken must return *ClientImpl")

		_, err := c.ResolveUserIDs(t.Context(), []string{"@Broken"})
		var ec *exit.Error
		if assert.ErrorAs(t, err, &ec) {
			assert.Equal(t, exit.General, ec.Code)
		}
	})

	t.Run("real traq case-insensitive", func(t *testing.T) {
		t.Parallel()
		requireTraqStack(t)

		c := testBotClient(t)
		exactIDs, err := c.ResolveUserIDs(t.Context(), []string{"@BOT_" + testBotName})
		assert.NoError(t, err)
		assert.Len(t, exactIDs, 1)

		lowerIDs, err := c.ResolveUserIDs(t.Context(), []string{"@bot_" + testBotName})
		assert.NoError(t, err)
		assert.Equal(t, exactIDs, lowerIDs)
	})
}
