package cli

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	gotraq "github.com/traPtitech/go-traq"
	"go.uber.org/mock/gomock"

	"github.com/akimon658/traq-cli/internal/domain/traq"
	"github.com/akimon658/traq-cli/internal/foundation/exit"
)

func TestMessageSend(t *testing.T) {
	t.Parallel()

	t.Run("ok", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().ResolveChannelID(gomock.Any(), "#general").Return("c1", nil)
		mc.EXPECT().PostMessage(gomock.Any(), "c1", "hello").Return(
			&gotraq.Message{Id: "m1", ChannelId: "c1", Content: "hello"}, nil,
		)
		stubEnrichment(mc)

		_, err := runCLIWithResolver(
			t, unitEnv(), stubResolve(mc, nil), "message", "send", "#general", "hello",
		)
		assert.NoError(t, err)
	})

	t.Run("channel not found", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().ResolveChannelID(gomock.Any(), "#does-not-exist").
			Return("", exit.Generalf("channel not found: %s", "#does-not-exist"))

		_, err := runCLIWithResolver(
			t, unitEnv(), stubResolve(mc, nil), "message", "send", "#does-not-exist", "hello",
		)
		var ec *exit.Error
		if assert.ErrorAs(t, err, &ec) {
			assert.Equal(t, exit.General, ec.Code)
		}
	})
}

func TestMessageGet(t *testing.T) {
	t.Parallel()

	const messageID = "33333333-3333-3333-3333-333333333333"

	t.Run("ok", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().GetMessage(gomock.Any(), messageID).
			Return(&gotraq.Message{Id: messageID, ChannelId: "c1", Content: "hello"}, nil)
		mc.EXPECT().GetChannelLabel(gomock.Any(), "c1").Return("#general")
		stubEnrichment(mc)

		_, err := runCLIWithResolver(
			t, unitEnv(), stubResolve(mc, nil), "message", "get", messageID,
		)
		assert.NoError(t, err)
	})

	t.Run("not found propagates", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().GetMessage(gomock.Any(), messageID).
			Return(nil, exit.Generalf("traQ API error (HTTP 404)"))

		_, err := runCLIWithResolver(
			t, unitEnv(), stubResolve(mc, nil), "message", "get", messageID,
		)
		var ec *exit.Error
		if assert.ErrorAs(t, err, &ec) {
			assert.Equal(t, exit.General, ec.Code)
		}
	})
}

func TestMessageList(t *testing.T) {
	t.Parallel()

	t.Run("ok", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().ResolveChannelID(gomock.Any(), "#general").Return("c1", nil)
		mc.EXPECT().GetChannelMessages(gomock.Any(), "c1", gomock.Any()).
			Return([]gotraq.Message{{Id: "m1", ChannelId: "c1", Content: "hello"}}, nil)
		stubEnrichment(mc)

		_, err := runCLIWithResolver(
			t, unitEnv(), stubResolve(mc, nil),
			"message", "list", "#general", "--limit", "10", "--show-unread=false",
		)
		assert.NoError(t, err)
	})

	t.Run("flexible since and until flags", func(t *testing.T) {
		t.Parallel()
		wantSince := time.Date(2026, time.January, 2, 0, 0, 0, 0, time.Local)
		wantUntil := time.Date(2026, time.January, 3, 15, 4, 0, 0, time.Local)
		var gotQuery traq.MessageQuery
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().ResolveChannelID(gomock.Any(), "#general").Return("c1", nil)
		mc.EXPECT().GetChannelMessages(gomock.Any(), "c1", gomock.Any()).DoAndReturn(
			func(_ context.Context, _ string, q traq.MessageQuery) ([]gotraq.Message, error) {
				gotQuery = q
				return []gotraq.Message{{Id: "m1", ChannelId: "c1", Content: "hello"}}, nil
			},
		)
		stubEnrichment(mc)

		_, err := runCLIWithResolver(
			t, unitEnv(), stubResolve(mc, nil),
			"message", "list", "#general",
			"--since", "2026-01-02",
			"--until", "2026-01-03 15:04",
			"--show-unread=false",
		)
		assert.NoError(t, err)
		gotSince, err := gotQuery.Since.Take()
		if assert.NoError(t, err) {
			assert.True(t, wantSince.Equal(gotSince))
		}
		gotUntil, err := gotQuery.Until.Take()
		if assert.NoError(t, err) {
			assert.True(t, wantUntil.Equal(gotUntil))
		}
	})

	t.Run("unread-only with no unread", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().ResolveChannelID(gomock.Any(), "#general").Return("c1", nil)
		mc.EXPECT().GetMyUnreadChannels(gomock.Any()).Return([]gotraq.UnreadChannel{}, nil)
		mc.EXPECT().Origin().Return("https://q.trap.jp").AnyTimes()

		_, err := runCLIWithResolver(
			t, unitEnv(), stubResolve(mc, nil),
			"message", "list", "#general", "--unread-only",
		)
		assert.NoError(t, err)
	})

	t.Run("channel not found", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().ResolveChannelID(gomock.Any(), "#does-not-exist").
			Return("", exit.Generalf("channel not found"))

		_, err := runCLIWithResolver(
			t, unitEnv(), stubResolve(mc, nil),
			"message", "list", "#does-not-exist", "--show-unread=false",
		)
		var ec *exit.Error
		if assert.ErrorAs(t, err, &ec) {
			assert.Equal(t, exit.General, ec.Code)
		}
	})
}

func TestMessageSearch(t *testing.T) {
	t.Parallel()

	t.Run("ok", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().SearchMessages(gomock.Any(), gomock.Any()).Return(
			&gotraq.MessageSearchResult{
				TotalHits: 1,
				Hits:      []gotraq.Message{{Id: "m1", Content: "hello foo"}},
			}, nil,
		)
		stubEnrichment(mc)

		_, err := runCLIWithResolver(
			t, unitEnv(), stubResolve(mc, nil), "message", "search", "foo",
		)
		assert.NoError(t, err)
	})

	t.Run("default sort and order", func(t *testing.T) {
		t.Parallel()
		var gotQuery traq.SearchQuery
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().SearchMessages(gomock.Any(), gomock.Any()).DoAndReturn(
			func(_ context.Context, q traq.SearchQuery) (*gotraq.MessageSearchResult, error) {
				gotQuery = q
				return &gotraq.MessageSearchResult{
					TotalHits: 1,
					Hits:      []gotraq.Message{{Id: "m1", Content: "hello foo"}},
				}, nil
			},
		)
		stubEnrichment(mc)

		_, err := runCLIWithResolver(
			t, unitEnv(), stubResolve(mc, nil), "message", "search", "foo",
		)
		assert.NoError(t, err)
		assert.Equal(t, "createdAt", gotQuery.Sort)
	})

	t.Run("explicit sort and order", func(t *testing.T) {
		t.Parallel()
		var gotQuery traq.SearchQuery
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().SearchMessages(gomock.Any(), gomock.Any()).DoAndReturn(
			func(_ context.Context, q traq.SearchQuery) (*gotraq.MessageSearchResult, error) {
				gotQuery = q
				return &gotraq.MessageSearchResult{
					TotalHits: 1,
					Hits:      []gotraq.Message{{Id: "m1", Content: "hello foo"}},
				}, nil
			},
		)
		stubEnrichment(mc)

		_, err := runCLIWithResolver(
			t, unitEnv(), stubResolve(mc, nil),
			"message", "search", "foo", "--sort", "updated", "--order", "asc",
		)
		assert.NoError(t, err)
		assert.Equal(t, "-updatedAt", gotQuery.Sort)
	})

	t.Run("flexible after and before flags", func(t *testing.T) {
		t.Parallel()
		wantAfter := time.Date(2026, time.January, 2, 0, 0, 0, 0, time.Local)
		wantBefore := time.Date(2026, time.January, 3, 15, 4, 5, 0, time.UTC)
		var gotQuery traq.SearchQuery
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().SearchMessages(gomock.Any(), gomock.Any()).DoAndReturn(
			func(_ context.Context, q traq.SearchQuery) (*gotraq.MessageSearchResult, error) {
				gotQuery = q
				return &gotraq.MessageSearchResult{
					TotalHits: 1,
					Hits:      []gotraq.Message{{Id: "m1", Content: "hello foo"}},
				}, nil
			},
		)
		stubEnrichment(mc)

		_, err := runCLIWithResolver(
			t, unitEnv(), stubResolve(mc, nil),
			"message", "search", "foo",
			"--after", "2026-01-02",
			"--before", "2026-01-03T15:04:05Z",
		)
		assert.NoError(t, err)
		gotAfter, err := gotQuery.After.Take()
		if assert.NoError(t, err) {
			assert.True(t, wantAfter.Equal(gotAfter))
		}
		gotBefore, err := gotQuery.Before.Take()
		if assert.NoError(t, err) {
			assert.True(t, wantBefore.Equal(gotBefore))
		}
	})

	t.Run("in channel not found", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().ResolveChannelID(gomock.Any(), "#does-not-exist").
			Return("", exit.Generalf("channel not found"))

		_, err := runCLIWithResolver(
			t, unitEnv(), stubResolve(mc, nil),
			"message", "search", "foo", "--in", "#does-not-exist",
		)
		var ec *exit.Error
		if assert.ErrorAs(t, err, &ec) {
			assert.Equal(t, exit.General, ec.Code)
		}
	})

	t.Run("from user not found is usage", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().ResolveUserIDs(gomock.Any(), []string{"@no-such-user-xyz"}).
			Return(nil, errors.New("user not found"))

		_, err := runCLIWithResolver(
			t, unitEnv(), stubResolve(mc, nil),
			"message", "search", "foo", "--from", "@no-such-user-xyz",
		)
		var ec *exit.Error
		if assert.ErrorAs(t, err, &ec) {
			assert.Equal(t, exit.Usage, ec.Code)
		}
	})
}
