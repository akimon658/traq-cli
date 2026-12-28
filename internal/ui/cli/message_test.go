package cli

import (
	"context"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/assert"
	gotraq "github.com/traPtitech/go-traq"
	"go.uber.org/mock/gomock"

	"github.com/akimon658/traq-cli/internal/domain/traq"
	"github.com/akimon658/traq-cli/internal/foundation/exit"
)

func TestMessageSend(t *testing.T) {
	t.Parallel()

	channelID := uuid.MustParse("11111111-1111-1111-1111-111111111111")

	t.Run("ok", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().ResolveChannelID(gomock.Any(), "#general").Return(channelID, nil)
		mc.EXPECT().PostMessage(gomock.Any(), channelID, "hello").Return(
			&gotraq.Message{Id: "m1", ChannelId: channelID.String(), Content: "hello"}, nil,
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
			Return(uuid.Nil(), exit.Generalf("channel not found: %s", "#does-not-exist"))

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
	messageUUID := uuid.MustParse(messageID)

	t.Run("ok", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().GetMessage(gomock.Any(), messageUUID).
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
		mc.EXPECT().GetMessage(gomock.Any(), messageUUID).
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

	channelID := uuid.MustParse("11111111-1111-1111-1111-111111111111")

	t.Run("ok", func(t *testing.T) {
		t.Parallel()
		var gotQuery traq.MessageQuery
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().ResolveChannelID(gomock.Any(), "#general").Return(channelID, nil)
		mc.EXPECT().GetChannelMessages(gomock.Any(), channelID, gomock.Any()).DoAndReturn(
			func(_ context.Context, _ uuid.UUID, q traq.MessageQuery) ([]gotraq.Message, error) {
				gotQuery = q
				return []gotraq.Message{
					{Id: "m1", ChannelId: channelID.String(), Content: "hello"},
				}, nil
			},
		)
		stubEnrichment(mc)

		_, err := runCLIWithResolver(
			t, unitEnv(), stubResolve(mc, nil),
			"message", "list", "#general", "--limit", "10", "--show-unread=false",
		)
		assert.NoError(t, err)
		assert.Equal(t, int32(10), gotQuery.Limit)
		assert.Equal(t, traq.OrderDesc, gotQuery.Order)
	})

	t.Run("flexible since and until flags", func(t *testing.T) {
		t.Parallel()
		wantSince := time.Date(2026, time.January, 2, 0, 0, 0, 0, time.Local)
		wantUntil := time.Date(2026, time.January, 3, 15, 4, 0, 0, time.Local)
		var gotQuery traq.MessageQuery
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().ResolveChannelID(gomock.Any(), "#general").Return(channelID, nil)
		mc.EXPECT().GetChannelMessages(gomock.Any(), channelID, gomock.Any()).DoAndReturn(
			func(_ context.Context, _ uuid.UUID, q traq.MessageQuery) ([]gotraq.Message, error) {
				gotQuery = q
				return []gotraq.Message{
					{Id: "m1", ChannelId: channelID.String(), Content: "hello"},
				}, nil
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
		assert.Equal(t, traq.OrderAsc, gotQuery.Order)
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
		mc.EXPECT().ResolveChannelID(gomock.Any(), "#general").Return(channelID, nil)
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
			Return(uuid.Nil(), exit.Generalf("channel not found"))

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

	t.Run("preserves api order", func(t *testing.T) {
		t.Parallel()
		base := time.Date(2026, 10, 17, 10, 0, 0, 0, time.UTC)
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().SearchMessages(gomock.Any(), gomock.Any()).Return(
			&gotraq.MessageSearchResult{
				TotalHits: 2,
				Hits: []gotraq.Message{
					{
						Id: "m2", Content: "newer foo",
						CreatedAt: base.Add(time.Minute), UpdatedAt: base.Add(time.Minute),
					},
					{
						Id: "m1", Content: "older foo",
						CreatedAt: base, UpdatedAt: base,
					},
				},
			}, nil,
		)
		stubEnrichment(mc)

		out, err := runCLIWithResolver(
			t, unitEnv(), stubResolve(mc, nil), "message", "search", "foo",
		)
		assert.NoError(t, err)
		i2 := strings.Index(out, "id:m2")
		i1 := strings.Index(out, "id:m1")
		if assert.NotEqual(t, -1, i2) && assert.NotEqual(t, -1, i1) {
			assert.Less(t, i2, i1, "search must preserve API order (desc)")
		}
	})

	t.Run("preserves updated sort order", func(t *testing.T) {
		t.Parallel()
		base := time.Date(2026, 10, 17, 10, 0, 0, 0, time.UTC)
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().SearchMessages(gomock.Any(), gomock.Any()).Return(
			&gotraq.MessageSearchResult{
				TotalHits: 3,
				Hits: []gotraq.Message{
					{
						Id: "m-updated", Content: "updated foo",
						CreatedAt: base.Add(time.Minute), UpdatedAt: base.Add(time.Hour),
					},
					{
						Id: "m-newest", Content: "newest foo",
						CreatedAt: base.Add(2 * time.Minute), UpdatedAt: base.Add(2 * time.Minute),
					},
					{
						Id: "m-oldest", Content: "oldest foo",
						CreatedAt: base, UpdatedAt: base,
					},
				},
			}, nil,
		)
		stubEnrichment(mc)

		out, err := runCLIWithResolver(
			t, unitEnv(), stubResolve(mc, nil),
			"message", "search", "foo", "--sort", "updated",
		)
		assert.NoError(t, err)
		iUpdated := strings.Index(out, "id:m-updated")
		iNewest := strings.Index(out, "id:m-newest")
		iOldest := strings.Index(out, "id:m-oldest")
		if assert.NotEqual(t, -1, iUpdated) &&
			assert.NotEqual(t, -1, iNewest) &&
			assert.NotEqual(t, -1, iOldest) {
			assert.Less(t, iUpdated, iNewest, "search must preserve API updated order")
			assert.Less(t, iNewest, iOldest, "search must preserve API updated order")
		}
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
		assert.Equal(t, traq.SortCreated, gotQuery.Sort)
		assert.Equal(t, traq.OrderDesc, gotQuery.Order)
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
		assert.Equal(t, traq.SortUpdated, gotQuery.Sort)
		assert.Equal(t, traq.OrderAsc, gotQuery.Order)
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

	t.Run("citation flag", func(t *testing.T) {
		t.Parallel()
		citation := uuid.MustParse("44444444-4444-4444-4444-444444444444")
		var gotQuery traq.SearchQuery
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().SearchMessages(gomock.Any(), gomock.Any()).DoAndReturn(
			func(_ context.Context, q traq.SearchQuery) (*gotraq.MessageSearchResult, error) {
				gotQuery = q
				return &gotraq.MessageSearchResult{}, nil
			},
		)
		stubEnrichment(mc)

		_, err := runCLIWithResolver(
			t, unitEnv(), stubResolve(mc, nil),
			"message", "search", "foo", "--citation", citation.String(),
		)
		assert.NoError(t, err)
		got, err := gotQuery.Citation.Take()
		if assert.NoError(t, err) {
			assert.Equal(t, citation, got)
		}
	})

	t.Run("in channel not found", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().ResolveChannelID(gomock.Any(), "#does-not-exist").
			Return(uuid.Nil(), exit.Generalf("channel not found"))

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
			Return(nil, exit.Usagef("user not found"))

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
