package cli

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/akimon658/traq-cli/internal/foundation/exit"
)

func TestMessageSearchInvalidFlags(t *testing.T) {
	t.Parallel()

	e := unitEnv()
	cases := map[string][]string{
		"limit-low":    {"message", "search", "foo", "--limit", "0"},
		"limit-high":   {"message", "search", "foo", "--limit", "101"},
		"offset-neg":   {"message", "search", "foo", "--offset=-1"},
		"offset-high":  {"message", "search", "foo", "--offset", "9901"},
		"sort":         {"message", "search", "foo", "--sort", "asc"},
		"sort-raw":     {"message", "search", "foo", "--sort=-createdAt"},
		"order":        {"message", "search", "foo", "--order", "up"},
		"after":        {"message", "search", "foo", "--after", "not-a-time"},
		"before":       {"message", "search", "foo", "--before", "not-a-time"},
		"citation":     {"message", "search", "foo", "--citation", "not-a-uuid"},
		"too-many-arg": {"message", "search", "a", "b"},
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, err := runCLI(t, e, args...)
			var ec *exit.Error
			if assert.ErrorAs(t, err, &ec) {
				assert.Equal(t, exit.Usage, ec.Code)
			}
		})
	}
}

func TestMessageGetInvalidArgs(t *testing.T) {
	t.Parallel()

	e := unitEnv()
	cases := map[string][]string{
		"no-arg":     {"message", "get"},
		"too-many":   {"message", "get", "33333333-3333-3333-3333-333333333333", "extra"},
		"invalid-id": {"message", "get", "not-a-uuid"},
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, err := runCLI(t, e, args...)
			var ec *exit.Error
			if assert.ErrorAs(t, err, &ec) {
				assert.Equal(t, exit.Usage, ec.Code)
			}
		})
	}
}

func TestMessageListInvalidFlags(t *testing.T) {
	t.Parallel()

	e := unitEnv()
	cases := map[string][]string{
		"limit":       {"message", "list", "#general", "--limit", "0"},
		"offset":      {"message", "list", "#general", "--offset=-1"},
		"order":       {"message", "list", "#general", "--order", "up"},
		"since":       {"message", "list", "#general", "--since", "not-a-time"},
		"since-empty": {"message", "list", "#general", "--since="},
		"until":       {"message", "list", "#general", "--until", "not-a-time"},
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, err := runCLI(t, e, args...)
			var ec *exit.Error
			if assert.ErrorAs(t, err, &ec) {
				assert.Equal(t, exit.Usage, ec.Code)
			}
		})
	}
}

func TestChannelListInvalidArgs(t *testing.T) {
	t.Parallel()

	e := unitEnv()
	cases := map[string][]string{
		"too-many": {"channel", "list", "#a", "#b"},
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, err := runCLI(t, e, args...)
			var ec *exit.Error
			if assert.ErrorAs(t, err, &ec) {
				assert.Equal(t, exit.Usage, ec.Code)
			}
		})
	}
}

func TestChannelUnreadRejectsArgs(t *testing.T) {
	t.Parallel()
	e := unitEnv()
	_, err := runCLI(t, e, "channel", "unread", "extra")
	assert.Error(t, err)
}

func TestFileDownloadInvalidArgs(t *testing.T) {
	t.Parallel()

	e := unitEnv()
	cases := map[string][]string{
		"no-arg":     {"file", "download"},
		"too-many":   {"file", "download", "33333333-3333-3333-3333-333333333333", "extra"},
		"invalid-id": {"file", "download", "not-a-uuid"},
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, err := runCLI(t, e, args...)
			var ec *exit.Error
			if assert.ErrorAs(t, err, &ec) {
				assert.Equal(t, exit.Usage, ec.Code)
			}
		})
	}
}
