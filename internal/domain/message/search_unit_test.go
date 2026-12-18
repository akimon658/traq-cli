package message

import (
	"context"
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

func validSearchOptions() SearchOptions {
	return SearchOptions{
		Limit: 10, Offset: 0, Sort: DefaultSearchSort, Order: DefaultSearchOrder,
	}
}

func TestService_Search(t *testing.T) {
	t.Parallel()

	hits := &gotraq.MessageSearchResult{
		TotalHits: 1,
		Hits:      []gotraq.Message{{Id: "m1", Content: "hello foo"}},
	}

	t.Run("ok", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().SearchMessages(gomock.Any(), gomock.Any()).Return(hits, nil)

		res, err := NewService(mc).Search(t.Context(), "foo", validSearchOptions())
		assert.NoError(t, err)
		assert.Equal(t, int64(1), res.TotalHits)
		assert.Len(t, res.Msgs, 1)
	})

	t.Run("invalid flags", func(t *testing.T) {
		t.Parallel()
		cases := map[string]SearchOptions{
			"limit-low": {
				Limit: 0, Sort: DefaultSearchSort, Order: DefaultSearchOrder,
			},
			"limit-high": {
				Limit: 101, Sort: DefaultSearchSort, Order: DefaultSearchOrder,
			},
			"offset-low": {
				Limit: 10, Offset: -1, Sort: DefaultSearchSort, Order: DefaultSearchOrder,
			},
			"offset-high": {
				Limit: 10, Offset: MaxSearchOffset + 1,
				Sort: DefaultSearchSort, Order: DefaultSearchOrder,
			},
		}
		for name, opts := range cases {
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				mc := traq.NewMockClient(gomock.NewController(t))
				_, err := NewService(mc).Search(t.Context(), "foo", opts)
				var ec *exit.Error
				if assert.ErrorAs(t, err, &ec) {
					assert.Equal(t, exit.Usage, ec.Code)
				}
			})
		}
	})

	t.Run("in channel not found", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().ResolveChannelID(gomock.Any(), "#does-not-exist").
			Return(uuid.Nil(), exit.Generalf("channel not found"))

		opts := validSearchOptions()
		opts.In = "#does-not-exist"
		_, err := NewService(mc).Search(t.Context(), "foo", opts)
		var ec *exit.Error
		if assert.ErrorAs(t, err, &ec) {
			assert.Equal(t, exit.General, ec.Code)
		}
	})

	t.Run("from user not found is usage", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().ResolveUserIDs(gomock.Any(), []string{"@no-such-user-xyz"}).
			Return(nil, exit.Usagef("user not found: @no-such-user-xyz"))

		opts := validSearchOptions()
		opts.From = []string{"@no-such-user-xyz"}
		_, err := NewService(mc).Search(t.Context(), "foo", opts)
		var ec *exit.Error
		if assert.ErrorAs(t, err, &ec) {
			assert.Equal(t, exit.Usage, ec.Code)
			assert.ErrorContains(t, err, "invalid from:")
			assert.NotContains(t, err.Error(), "--from")
		}
	})

	t.Run("to user not found is usage", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().ResolveUserIDs(gomock.Any(), []string{"@no-such-user-xyz"}).
			Return(nil, exit.Usagef("user not found: @no-such-user-xyz"))

		opts := validSearchOptions()
		opts.To = []string{"@no-such-user-xyz"}
		_, err := NewService(mc).Search(t.Context(), "foo", opts)
		var ec *exit.Error
		if assert.ErrorAs(t, err, &ec) {
			assert.Equal(t, exit.Usage, ec.Code)
			assert.ErrorContains(t, err, "invalid to:")
			assert.NotContains(t, err.Error(), "--to")
		}
	})

	t.Run("from resolve runtime error propagates", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().ResolveUserIDs(gomock.Any(), []string{"bad"}).
			Return(nil, exit.Generalf("invalid user ID \"bad\": invalid uuid"))

		opts := validSearchOptions()
		opts.From = []string{"bad"}
		_, err := NewService(mc).Search(t.Context(), "foo", opts)
		var ec *exit.Error
		if assert.ErrorAs(t, err, &ec) {
			assert.Equal(t, exit.General, ec.Code)
			assert.NotContains(t, err.Error(), "invalid from:")
		}
	})

	t.Run("empty hits skip enrichment", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().SearchMessages(gomock.Any(), gomock.Any()).Return(
			&gotraq.MessageSearchResult{TotalHits: 0, Hits: []gotraq.Message{}}, nil,
		)

		res, err := NewService(mc).Search(t.Context(), "foo", validSearchOptions())
		assert.NoError(t, err)
		assert.Empty(t, res.Msgs)
	})

	t.Run("sort and order mapping", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name  string
			sort  traq.SearchSort
			order traq.Order
		}{
			{"created desc", traq.SortCreated, traq.OrderDesc},
			{"created asc", traq.SortCreated, traq.OrderAsc},
			{"updated desc", traq.SortUpdated, traq.OrderDesc},
			{"updated asc", traq.SortUpdated, traq.OrderAsc},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				var gotQuery traq.SearchQuery
				mc := traq.NewMockClient(gomock.NewController(t))
				mc.EXPECT().SearchMessages(gomock.Any(), gomock.Any()).DoAndReturn(
					func(
						_ context.Context,
						q traq.SearchQuery,
					) (*gotraq.MessageSearchResult, error) {
						gotQuery = q
						return hits, nil
					},
				)

				opts := validSearchOptions()
				opts.Sort = tc.sort
				opts.Order = tc.order
				res, err := NewService(mc).Search(t.Context(), "foo", opts)
				assert.NoError(t, err)
				assert.Equal(t, tc.sort, gotQuery.Sort)
				assert.Equal(t, tc.order, gotQuery.Order)
				assert.Equal(t, tc.sort, res.Sort)
				assert.Equal(t, tc.order, res.Order)
			})
		}
	})

	t.Run("citation mapping", func(t *testing.T) {
		t.Parallel()
		citation := uuid.MustParse("33333333-3333-3333-3333-333333333333")
		var gotQuery traq.SearchQuery
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().SearchMessages(gomock.Any(), gomock.Any()).DoAndReturn(
			func(_ context.Context, q traq.SearchQuery) (*gotraq.MessageSearchResult, error) {
				gotQuery = q
				return hits, nil
			},
		)

		opts := validSearchOptions()
		opts.Citation = optional.Some(citation)
		_, err := NewService(mc).Search(t.Context(), "foo", opts)
		assert.NoError(t, err)
		gotCitation, err := gotQuery.Citation.Take()
		if assert.NoError(t, err) {
			assert.Equal(t, citation, gotCitation)
		}
	})

	t.Run("word and time options mapping", func(t *testing.T) {
		t.Parallel()
		wantAfter := time.Date(2026, time.January, 2, 0, 0, 0, 0, time.UTC)
		wantBefore := time.Date(2026, time.January, 3, 0, 0, 0, 0, time.UTC)
		var gotQuery traq.SearchQuery
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().SearchMessages(gomock.Any(), gomock.Any()).DoAndReturn(
			func(_ context.Context, q traq.SearchQuery) (*gotraq.MessageSearchResult, error) {
				gotQuery = q
				return hits, nil
			},
		)

		opts := validSearchOptions()
		opts.After = optional.Some(wantAfter)
		opts.Before = optional.Some(wantBefore)
		_, err := NewService(mc).Search(t.Context(), "foo", opts)
		assert.NoError(t, err)
		word, err := gotQuery.Word.Take()
		assert.NoError(t, err)
		assert.Equal(t, "foo", word)
		gotAfter, err := gotQuery.After.Take()
		assert.NoError(t, err)
		assert.True(t, wantAfter.Equal(gotAfter))
		gotBefore, err := gotQuery.Before.Take()
		assert.NoError(t, err)
		assert.True(t, wantBefore.Equal(gotBefore))
	})
}
