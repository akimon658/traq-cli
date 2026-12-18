package traq

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/traPtitech/go-traq"

	"github.com/akimon658/traq-cli/internal/domain/auth"
	dtraq "github.com/akimon658/traq-cli/internal/domain/traq"
)

func TestGetUsersIncludesSuspended(t *testing.T) {
	t.Parallel()
	const body = `[{
		"id": "u1",
		"name": "alice",
		"displayName": "Alice",
		"iconFileId": "",
		"bot": false,
		"state": 2,
		"updatedAt": "2026-10-17T10:00:00Z"
	}]`

	queries := make(chan string, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v3/users" {
			http.NotFound(w, r)
			return
		}
		queries <- r.URL.Query().Get("include-suspended")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	// 認証情報なし (--token 相当) のトークンでスコープ検査を素通りさせる。
	svc := NewService(srv.URL, "test", nil, nil)
	c := svc.WithToken(&ResolvedToken{Token: &auth.Token{AccessToken: "token"}})
	users, err := c.GetUsers(t.Context())
	if assert.NoError(t, err) {
		assert.Equal(t, "true", <-queries,
			"include-suspended=true must be sent to resolve suspended users")
		if assert.Len(t, users, 1) {
			assert.Equal(t, "u1", users[0].Id)
			assert.Equal(t, traq.USERACCOUNTSTATE_suspended, users[0].State)
			assert.Equal(t, time.Date(2026, 10, 17, 10, 0, 0, 0, time.UTC), users[0].UpdatedAt)
		}
	}
}

func TestService_rawSearchMessages(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		sort  dtraq.SearchSort
		order dtraq.Order
		want  string
	}{
		{"created desc", dtraq.SortCreated, dtraq.OrderDesc, "createdAt"},
		{"created asc", dtraq.SortCreated, dtraq.OrderAsc, "-createdAt"},
		{"updated desc", dtraq.SortUpdated, dtraq.OrderDesc, "updatedAt"},
		{"updated asc", dtraq.SortUpdated, dtraq.OrderAsc, "-updatedAt"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			gotSort := make(chan string, 1)
			srv := httptest.NewServer(
				http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					gotSort <- r.URL.Query().Get("sort")
					w.Header().Set("Content-Type", "application/json")
					_, _ = w.Write([]byte(`{"totalHits":0,"hits":[]}`))
				}),
			)
			t.Cleanup(srv.Close)

			svc := NewService(srv.URL, "test", nil, nil)
			_, _, err := svc.rawSearchMessages(
				TokenContext(t.Context(), "token"),
				dtraq.SearchQuery{
					Limit: 10,
					Sort:  tc.sort,
					Order: tc.order,
				},
			)
			if assert.NoError(t, err) {
				assert.Equal(t, tc.want, <-gotSort)
			}
		})
	}
}
