package message

import (
	"context"
	"errors"
	"testing"
	"time"
	"uuid"

	"github.com/moznion/go-optional"
	"github.com/stretchr/testify/assert"
	gotraq "github.com/traPtitech/go-traq"
	"go.uber.org/mock/gomock"

	"github.com/akimon658/traq-cli/internal/domain/traq"
	"github.com/akimon658/traq-cli/internal/foundation/exit"
)

func validListOptions() ListOptions {
	return ListOptions{Limit: 10, ShowUnread: false}
}

func TestService_List(t *testing.T) {
	t.Parallel()

	channelID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	msgs := []gotraq.Message{{Id: "m1", ChannelId: channelID.String(), Content: "hello"}}

	t.Run("ok", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().ResolveChannelID(gomock.Any(), "#general").Return(channelID, nil)
		mc.EXPECT().GetChannelMessages(gomock.Any(), channelID, gomock.Any()).Return(msgs, nil)

		res, err := NewService(mc).List(t.Context(), "#general", validListOptions())
		assert.NoError(t, err)
		assert.Len(t, res.Msgs, 1)
		assert.Equal(t, "#general", res.Label)
	})

	t.Run("invalid flags", func(t *testing.T) {
		t.Parallel()
		cases := map[string]ListOptions{
			"limit": {Limit: 0},
		}
		for name, opts := range cases {
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				mc := traq.NewMockClient(gomock.NewController(t))
				_, err := NewService(mc).List(t.Context(), "#general", opts)
				var ec *exit.Error
				if assert.ErrorAs(t, err, &ec) {
					assert.Equal(t, exit.Usage, ec.Code)
				}
			})
		}
	})

	t.Run("channel not found", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().ResolveChannelID(gomock.Any(), "#does-not-exist").
			Return(uuid.Nil(), exit.Generalf("channel not found"))

		_, err := NewService(mc).List(t.Context(), "#does-not-exist", validListOptions())
		var ec *exit.Error
		if assert.ErrorAs(t, err, &ec) {
			assert.Equal(t, exit.General, ec.Code)
		}
	})

	t.Run("unread-only with no unread skips fetch", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().ResolveChannelID(gomock.Any(), "#general").Return(channelID, nil)
		mc.EXPECT().GetMyUnreadChannels(gomock.Any()).Return([]gotraq.UnreadChannel{}, nil)

		res, err := NewService(mc).
			List(t.Context(), "#general", ListOptions{
				Limit: 10, UnreadOnly: true,
			})
		assert.NoError(t, err)
		assert.True(t, res.UnreadOnly)
		assert.Empty(t, res.Msgs)
	})

	t.Run("range unspecified uses desc", func(t *testing.T) {
		t.Parallel()
		var gotQuery traq.MessageQuery
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().ResolveChannelID(gomock.Any(), "#general").Return(channelID, nil)
		mc.EXPECT().GetChannelMessages(gomock.Any(), channelID, gomock.Any()).DoAndReturn(
			func(_ context.Context, _ uuid.UUID, q traq.MessageQuery) ([]gotraq.Message, error) {
				gotQuery = q
				return msgs, nil
			},
		)

		_, err := NewService(mc).List(t.Context(), "#general", validListOptions())
		assert.NoError(t, err)
		assert.Equal(t, traq.OrderDesc, gotQuery.Order)
	})

	t.Run("until only uses desc", func(t *testing.T) {
		t.Parallel()
		until := time.Date(2026, time.October, 18, 9, 0, 0, 0, time.UTC)
		var gotQuery traq.MessageQuery
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().ResolveChannelID(gomock.Any(), "#general").Return(channelID, nil)
		mc.EXPECT().GetChannelMessages(gomock.Any(), channelID, gomock.Any()).DoAndReturn(
			func(_ context.Context, _ uuid.UUID, q traq.MessageQuery) ([]gotraq.Message, error) {
				gotQuery = q
				return msgs, nil
			},
		)

		opts := validListOptions()
		opts.Until = optional.Some(until)
		_, err := NewService(mc).List(t.Context(), "#general", opts)
		assert.NoError(t, err)
		assert.Equal(t, traq.OrderDesc, gotQuery.Order)
	})

	t.Run("since only uses asc", func(t *testing.T) {
		t.Parallel()
		since := time.Date(2026, time.October, 17, 9, 0, 0, 0, time.UTC)
		var gotQuery traq.MessageQuery
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().ResolveChannelID(gomock.Any(), "#general").Return(channelID, nil)
		mc.EXPECT().GetChannelMessages(gomock.Any(), channelID, gomock.Any()).DoAndReturn(
			func(_ context.Context, _ uuid.UUID, q traq.MessageQuery) ([]gotraq.Message, error) {
				gotQuery = q
				return msgs, nil
			},
		)

		opts := validListOptions()
		opts.Since = optional.Some(since)
		_, err := NewService(mc).List(t.Context(), "#general", opts)
		assert.NoError(t, err)
		assert.Equal(t, traq.OrderAsc, gotQuery.Order)
	})

	t.Run("forwards since and until", func(t *testing.T) {
		t.Parallel()
		wantSince := time.Date(2026, time.October, 17, 9, 0, 0, 0, time.UTC)
		wantUntil := time.Date(2026, time.October, 18, 9, 0, 0, 0, time.UTC)
		var gotQuery traq.MessageQuery
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().ResolveChannelID(gomock.Any(), "#general").Return(channelID, nil)
		mc.EXPECT().GetChannelMessages(gomock.Any(), channelID, gomock.Any()).DoAndReturn(
			func(_ context.Context, _ uuid.UUID, q traq.MessageQuery) ([]gotraq.Message, error) {
				gotQuery = q
				return msgs, nil
			},
		)

		opts := validListOptions()
		opts.Since = optional.Some(wantSince)
		opts.Until = optional.Some(wantUntil)
		_, err := NewService(mc).List(t.Context(), "#general", opts)
		assert.NoError(t, err)
		assert.Equal(t, traq.OrderAsc, gotQuery.Order)
		gotSince, err := gotQuery.Since.Take()
		assert.NoError(t, err)
		assert.True(t, wantSince.Equal(gotSince))
		gotUntil, err := gotQuery.Until.Take()
		assert.NoError(t, err)
		assert.True(t, wantUntil.Equal(gotUntil))
	})

	t.Run("unread-only uses asc and unread since", func(t *testing.T) {
		t.Parallel()
		unreadSince := time.Date(2026, 10, 17, 10, 0, 0, 0, time.UTC)
		unread := gotraq.UnreadChannel{
			ChannelId: channelID.String(), Count: 1, Since: unreadSince,
		}
		var gotQuery traq.MessageQuery
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().ResolveChannelID(gomock.Any(), channelID.String()).Return(channelID, nil)
		mc.EXPECT().GetMyUnreadChannels(gomock.Any()).
			Return([]gotraq.UnreadChannel{unread}, nil)
		mc.EXPECT().GetChannelMessages(gomock.Any(), channelID, gomock.Any()).DoAndReturn(
			func(_ context.Context, _ uuid.UUID, q traq.MessageQuery) ([]gotraq.Message, error) {
				gotQuery = q
				return msgs, nil
			},
		)

		opts := ListOptions{Limit: 10, UnreadOnly: true, ShowUnread: false}
		res, err := NewService(mc).List(t.Context(), channelID.String(), opts)
		assert.NoError(t, err)
		assert.Len(t, res.Msgs, 1)
		assert.Equal(t, traq.OrderAsc, gotQuery.Order)
		gotSince, err := gotQuery.Since.Take()
		assert.NoError(t, err)
		assert.True(t, unreadSince.Equal(gotSince))
		assert.True(t, gotQuery.Inclusive)
	})

	t.Run("unread-only with until uses asc", func(t *testing.T) {
		t.Parallel()
		unreadSince := time.Date(2026, time.October, 17, 10, 0, 0, 0, time.UTC)
		until := time.Date(2026, time.October, 18, 0, 0, 0, 0, time.UTC)
		unread := gotraq.UnreadChannel{
			ChannelId: channelID.String(), Count: 1, Since: unreadSince,
		}
		var gotQuery traq.MessageQuery
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().ResolveChannelID(gomock.Any(), channelID.String()).Return(channelID, nil)
		mc.EXPECT().GetMyUnreadChannels(gomock.Any()).
			Return([]gotraq.UnreadChannel{unread}, nil)
		mc.EXPECT().GetChannelMessages(gomock.Any(), channelID, gomock.Any()).DoAndReturn(
			func(_ context.Context, _ uuid.UUID, q traq.MessageQuery) ([]gotraq.Message, error) {
				gotQuery = q
				return msgs, nil
			},
		)

		opts := ListOptions{
			Limit: 10, UnreadOnly: true, ShowUnread: false,
			Until: optional.Some(until),
		}
		_, err := NewService(mc).List(t.Context(), channelID.String(), opts)
		assert.NoError(t, err)
		assert.Equal(t, traq.OrderAsc, gotQuery.Order)
		gotUntil, err := gotQuery.Until.Take()
		assert.NoError(t, err)
		assert.True(t, until.Equal(gotUntil))
	})

	t.Run("unread-only intersects since", func(t *testing.T) {
		t.Parallel()
		base := time.Date(2026, 10, 17, 10, 0, 0, 0, time.UTC)
		unread := gotraq.UnreadChannel{ChannelId: channelID.String(), Count: 1, Since: base}
		wantSince := base.Add(time.Second)
		var gotQuery traq.MessageQuery
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().ResolveChannelID(gomock.Any(), channelID.String()).Return(channelID, nil)
		mc.EXPECT().GetMyUnreadChannels(gomock.Any()).
			Return([]gotraq.UnreadChannel{unread}, nil)
		// --since が未読 since より後なら新しい方が採用される。取得は1回だけ行われる
		mc.EXPECT().GetChannelMessages(gomock.Any(), channelID, gomock.Any()).DoAndReturn(
			func(_ context.Context, _ uuid.UUID, q traq.MessageQuery) ([]gotraq.Message, error) {
				gotQuery = q
				return msgs, nil
			},
		)

		opts := ListOptions{
			Limit: 10, UnreadOnly: true, ShowUnread: false,
			Since: optional.Some(wantSince),
		}
		res, err := NewService(mc).List(t.Context(), channelID.String(), opts)
		assert.NoError(t, err)
		assert.Len(t, res.Msgs, 1)
		assert.Equal(t, traq.OrderAsc, gotQuery.Order)
		gotSince, err := gotQuery.Since.Take()
		assert.NoError(t, err)
		assert.True(t, wantSince.Equal(gotSince))
		assert.True(t, gotQuery.Inclusive)
	})

	t.Run("fetch failure propagates", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().ResolveChannelID(gomock.Any(), "#general").Return(channelID, nil)
		mc.EXPECT().GetChannelMessages(gomock.Any(), channelID, gomock.Any()).
			Return(nil, errors.New("fetch failed"))

		_, err := NewService(mc).List(t.Context(), "#general", validListOptions())
		assert.Error(t, err)
	})

	t.Run("show-unread failure is ignored", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().ResolveChannelID(gomock.Any(), "#general").Return(channelID, nil)
		mc.EXPECT().GetChannelMessages(gomock.Any(), channelID, gomock.Any()).Return(msgs, nil)
		mc.EXPECT().GetMyUnreadChannels(gomock.Any()).
			Return(nil, errors.New("unread failed")).AnyTimes()

		opts := validListOptions()
		opts.ShowUnread = true
		res, err := NewService(mc).List(t.Context(), "#general", opts)
		assert.NoError(t, err)
		assert.True(t, res.Unread.IsNone(), "unread should be empty, got %v", res.Unread)
		_ = optional.None[gotraq.UnreadChannel]()
	})
}
