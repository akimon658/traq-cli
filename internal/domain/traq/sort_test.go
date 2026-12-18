package traq

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSearchSort_String(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "created", SortCreated.String())
	assert.Equal(t, "updated", SortUpdated.String())
	assert.Equal(t, "", SearchSort(99).String())
}

func TestSearchSort_MarshalText(t *testing.T) {
	t.Parallel()

	t.Run("valid", func(t *testing.T) {
		t.Parallel()
		for _, tc := range []struct {
			sort SearchSort
			want string
		}{
			{SortCreated, "created"},
			{SortUpdated, "updated"},
		} {
			got, err := tc.sort.MarshalText()
			assert.NoError(t, err)
			assert.Equal(t, []byte(tc.want), got)
		}
	})

	t.Run("invalid", func(t *testing.T) {
		t.Parallel()
		got, err := SearchSort(99).MarshalText()
		assert.ErrorContains(t, err, "invalid sort: 99")
		assert.Nil(t, got)
	})
}

func TestSearchSort_UnmarshalText(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		input   string
		want    SearchSort
		wantErr string
	}{
		"created": {input: "created", want: SortCreated},
		"updated": {input: "updated", want: SortUpdated},
		"invalid": {input: "asc", wantErr: `invalid sort "asc" (expected "created" or "updated")`},
		"empty":   {input: "", wantErr: `invalid sort "" (expected "created" or "updated")`},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var got SearchSort
			err := got.UnmarshalText([]byte(tc.input))
			if tc.wantErr != "" {
				assert.ErrorContains(t, err, tc.wantErr)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}
