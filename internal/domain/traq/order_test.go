package traq

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOrder_String(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "desc", OrderDesc.String())
	assert.Equal(t, "asc", OrderAsc.String())
	assert.Equal(t, "", Order(99).String())
}

func TestOrder_MarshalText(t *testing.T) {
	t.Parallel()

	t.Run("valid", func(t *testing.T) {
		t.Parallel()
		for _, tc := range []struct {
			order Order
			want  string
		}{
			{OrderDesc, "desc"},
			{OrderAsc, "asc"},
		} {
			got, err := tc.order.MarshalText()
			assert.NoError(t, err)
			assert.Equal(t, []byte(tc.want), got)
		}
	})

	t.Run("invalid", func(t *testing.T) {
		t.Parallel()
		got, err := Order(99).MarshalText()
		assert.ErrorContains(t, err, "invalid order: 99")
		assert.Nil(t, got)
	})
}

func TestOrder_UnmarshalText(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		input   string
		want    Order
		wantErr string
	}{
		"desc":    {input: "desc", want: OrderDesc},
		"asc":     {input: "asc", want: OrderAsc},
		"invalid": {input: "up", wantErr: `invalid order "up" (expected "asc" or "desc")`},
		"empty":   {input: "", wantErr: `invalid order "" (expected "asc" or "desc")`},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var got Order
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
