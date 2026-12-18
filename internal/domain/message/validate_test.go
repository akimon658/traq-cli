package message

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/akimon658/traq-cli/internal/domain/traq"
	"github.com/akimon658/traq-cli/internal/foundation/exit"
)

func TestValidateListOptions(t *testing.T) {
	t.Parallel()

	t.Run("valid", func(t *testing.T) {
		t.Parallel()
		assert.NoError(t, ValidateListOptions(ListOptions{Limit: 10, Offset: 0}))
	})

	t.Run("invalid", func(t *testing.T) {
		t.Parallel()
		cases := map[string]ListOptions{
			"limit":  {Limit: 0},
			"offset": {Limit: 10, Offset: -1},
			"order":  {Limit: 10, Order: traq.Order(99)},
		}
		for name, opts := range cases {
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				err := ValidateListOptions(opts)
				var ec *exit.Error
				if assert.ErrorAs(t, err, &ec) {
					assert.Equal(t, exit.Usage, ec.Code)
					assert.NotContains(t, err.Error(), "--")
				}
			})
		}
	})
}

func TestValidateSearchOptions(t *testing.T) {
	t.Parallel()

	t.Run("valid", func(t *testing.T) {
		t.Parallel()
		assert.NoError(t, ValidateSearchOptions(
			"foo",
			SearchOptions{Limit: 10, Offset: 0, Sort: traq.SortUpdated},
		))
	})

	t.Run("invalid", func(t *testing.T) {
		t.Parallel()
		cases := map[string]SearchOptions{
			"limit-low":  {Limit: 0},
			"limit-high": {Limit: MaxSearchLimit + 1},
			"offset-low": {Limit: 10, Offset: -1},
			"offset-high": {
				Limit: 10, Offset: MaxSearchOffset + 1,
			},
			"sort":  {Limit: 10, Sort: traq.SearchSort(99)},
			"order": {Limit: 10, Order: traq.Order(99)},
		}
		for name, opts := range cases {
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				err := ValidateSearchOptions("foo", opts)
				var ec *exit.Error
				if assert.ErrorAs(t, err, &ec) {
					assert.Equal(t, exit.Usage, ec.Code)
					assert.NotContains(t, err.Error(), "--")
				}
			})
		}
	})
}
