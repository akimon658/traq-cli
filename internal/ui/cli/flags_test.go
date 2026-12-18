package cli

import (
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/assert"

	"github.com/akimon658/traq-cli/internal/domain/auth"
	"github.com/akimon658/traq-cli/internal/domain/traq"
)

func TestUUIDFlag(t *testing.T) {
	t.Parallel()

	f := &uuidFlag{}
	assert.Equal(t, "uuid", f.Type())
	assert.Empty(t, f.String())
	assert.True(t, f.opt.IsNone())

	want := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	assert.NoError(t, f.Set(want.String()))
	got, err := f.opt.Take()
	if assert.NoError(t, err) {
		assert.Equal(t, want, got)
	}
	assert.Equal(t, want.String(), f.String())

	assert.EqualError(t, f.Set("not-a-uuid"), "invalid uuid")
	assert.Equal(t, want.String(), f.String())

	assert.NoError(t, f.Set(""))
	assert.True(t, f.opt.IsNone())
	assert.Empty(t, f.String())
}

func TestOrderFlag(t *testing.T) {
	t.Parallel()

	f := &orderFlag{order: traq.OrderDesc}
	assert.Equal(t, "order", f.Type())
	assert.Equal(t, "desc", f.String())

	assert.NoError(t, f.Set("asc"))
	assert.Equal(t, traq.OrderAsc, f.order)
	assert.Equal(t, "asc", f.String())

	assert.Error(t, f.Set("up"))
	assert.Equal(t, "asc", f.String())
}

func TestSearchSortFlag(t *testing.T) {
	t.Parallel()

	f := &searchSortFlag{sort: traq.SortCreated}
	assert.Equal(t, "sort", f.Type())
	assert.Equal(t, "created", f.String())

	assert.NoError(t, f.Set("updated"))
	assert.Equal(t, traq.SortUpdated, f.sort)
	assert.Equal(t, "updated", f.String())

	assert.Error(t, f.Set("asc"))
	assert.Equal(t, "updated", f.String())
}

func TestScopesFlag(t *testing.T) {
	t.Parallel()

	f := &scopesFlag{scopes: []auth.Scope{auth.ScopeRead}}
	assert.Equal(t, "scopes", f.Type())
	assert.Equal(t, "read", f.String())

	assert.NoError(t, f.Set("write"))
	assert.Equal(t, []auth.Scope{auth.ScopeRead, auth.ScopeWrite}, f.scopes)
	assert.Equal(t, "read,write", f.String())

	assert.NoError(t, f.Set("read"))
	assert.Equal(t, []auth.Scope{auth.ScopeRead}, f.scopes)
	assert.Equal(t, "read", f.String())

	assert.ErrorContains(t, f.Set("manage_bot"), "unsupported scope: manage_bot")
	assert.Equal(t, "read", f.String())
}

func TestParseTime(t *testing.T) {
	t.Parallel()

	const (
		jstOffsetSeconds = 9 * 60 * 60
		estOffsetSeconds = -5 * 60 * 60
	)
	jst := time.FixedZone("JST", jstOffsetSeconds)
	est := time.FixedZone("EST", estOffsetSeconds)

	t.Run("valid formats", func(t *testing.T) {
		t.Parallel()
		cases := map[string]struct {
			input     string
			want      time.Time
			wantLocal bool
		}{
			"rfc3339-utc": {
				input: "2026-01-02T15:04:05Z",
				want:  time.Date(2026, time.January, 2, 15, 4, 5, 0, time.UTC),
			},
			"rfc3339-offset": {
				input: "2026-01-02T15:04:05+09:00",
				want:  time.Date(2026, time.January, 2, 15, 4, 5, 0, jst),
			},
			"rfc3339-negative-offset": {
				input: "2026-01-02T15:04:05-05:00",
				want:  time.Date(2026, time.January, 2, 15, 4, 5, 0, est),
			},
			"rfc3339-nano": {
				input: "2026-01-02T15:04:05.123456789Z",
				want:  time.Date(2026, time.January, 2, 15, 4, 5, 123456789, time.UTC),
			},
			"space-seconds-tz": {
				input: "2026-01-02 15:04:05+09:00",
				want:  time.Date(2026, time.January, 2, 15, 4, 5, 0, jst),
			},
			"space-nano-utc": {
				input: "2026-01-02 15:04:05.5Z",
				want:  time.Date(2026, time.January, 2, 15, 4, 5, 500000000, time.UTC),
			},
			"t-minutes-tz": {
				input: "2026-01-02T15:04+09:00",
				want:  time.Date(2026, time.January, 2, 15, 4, 0, 0, jst),
			},
			"space-minutes-utc": {
				input: "2026-01-02 15:04Z",
				want:  time.Date(2026, time.January, 2, 15, 4, 0, 0, time.UTC),
			},
			"local-t-seconds": {
				input:     "2026-01-02T15:04:05",
				want:      time.Date(2026, time.January, 2, 15, 4, 5, 0, time.Local),
				wantLocal: true,
			},
			"local-t-nano": {
				input:     "2026-01-02T15:04:05.25",
				want:      time.Date(2026, time.January, 2, 15, 4, 5, 250000000, time.Local),
				wantLocal: true,
			},
			"local-space-seconds": {
				input:     "2026-01-02 15:04:05",
				want:      time.Date(2026, time.January, 2, 15, 4, 5, 0, time.Local),
				wantLocal: true,
			},
			"local-t-minutes": {
				input:     "2026-01-02T15:04",
				want:      time.Date(2026, time.January, 2, 15, 4, 0, 0, time.Local),
				wantLocal: true,
			},
			"local-space-minutes": {
				input:     "2026-01-02 15:04",
				want:      time.Date(2026, time.January, 2, 15, 4, 0, 0, time.Local),
				wantLocal: true,
			},
			"date-only": {
				input:     "2026-01-02",
				want:      time.Date(2026, time.January, 2, 0, 0, 0, 0, time.Local),
				wantLocal: true,
			},
			"surrounding-whitespace": {
				input:     "  2026-01-02  ",
				want:      time.Date(2026, time.January, 2, 0, 0, 0, 0, time.Local),
				wantLocal: true,
			},
		}

		for name, tc := range cases {
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				got, err := parseTime(tc.input)
				if assert.NoError(t, err) {
					assert.True(t, tc.want.Equal(got), "want %s, got %s", tc.want, got)
					if tc.wantLocal {
						assert.Same(t, time.Local, got.Location())
					}
				}
			})
		}
	})

	t.Run("invalid formats", func(t *testing.T) {
		t.Parallel()
		invalid := map[string]string{
			"empty":         "",
			"whitespace":    "   ",
			"garbage":       "not-a-time",
			"slash-date":    "2026/01/02",
			"year-month":    "2026-01",
			"hour-only":     "2026-01-02T15",
			"time-only":     "15:04:05",
			"invalid-month": "2026-13-01",
			"invalid-day":   "2026-02-30",
			"trailing-dot":  "2026-01-02T15:04:05.Z",
			"date-with-tz":  "2026-01-02Z",
		}
		for name, input := range invalid {
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				_, err := parseTime(input)
				assert.ErrorIs(t, err, errInvalidTime)
			})
		}
	})
}

func TestTimeFlag(t *testing.T) {
	t.Parallel()

	f := &timeFlag{}
	assert.Equal(t, "datetime", f.Type())
	assert.Empty(t, f.String())
	assert.True(t, f.opt.IsNone())

	wantLocal := time.Date(2026, time.January, 2, 0, 0, 0, 0, time.Local)
	assert.NoError(t, f.Set("2026-01-02"))
	got, err := f.opt.Take()
	if assert.NoError(t, err) {
		assert.True(t, wantLocal.Equal(got))
	}
	assert.Equal(t, wantLocal.Format(time.RFC3339Nano), f.String())

	// 2回目の Set で上書きされる
	assert.NoError(t, f.Set("2026-01-03T12:34:56Z"))
	got, err = f.opt.Take()
	if assert.NoError(t, err) {
		assert.True(t, time.Date(2026, time.January, 3, 12, 34, 56, 0, time.UTC).Equal(got))
	}
	assert.Equal(t, "2026-01-03T12:34:56Z", f.String())

	// 不正な値・空文字ではエラーを返し、直前の値を壊さない
	assert.ErrorIs(t, f.Set("not-a-time"), errInvalidTime)
	assert.ErrorIs(t, f.Set(""), errInvalidTime)
	assert.Equal(t, "2026-01-03T12:34:56Z", f.String())
}
