package cli

import (
	"testing"
	"time"

	"github.com/moznion/go-optional"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/akimon658/traq-cli/internal/domain/auth"
	"github.com/akimon658/traq-cli/internal/foundation/config"
	"github.com/akimon658/traq-cli/internal/foundation/exit"
)

func TestAuthLogin(t *testing.T) {
	t.Parallel()

	t.Run("usage without flags", func(t *testing.T) {
		t.Parallel()
		_, err := runCLI(t, unitEnv(), "auth", "login")
		var ec *exit.Error
		if assert.ErrorAs(t, err, &ec) {
			assert.Equal(t, exit.Usage, ec.Code)
		}
		assert.ErrorContains(t, err, "specify either --browser, --manual or --token")
	})

	t.Run("usage browser and manual", func(t *testing.T) {
		t.Parallel()
		_, err := runCLI(t, unitEnv(), "auth", "login", "--browser", "--manual")
		var ec *exit.Error
		if assert.ErrorAs(t, err, &ec) {
			assert.Equal(t, exit.Usage, ec.Code)
		}
		assert.ErrorContains(t, err, "cannot combine --browser with --manual")
	})

	t.Run("usage token and manual", func(t *testing.T) {
		t.Parallel()
		_, err := runCLI(t, unitEnv(), "auth", "login", "--manual", "--token", "t")
		var ec *exit.Error
		if assert.ErrorAs(t, err, &ec) {
			assert.Equal(t, exit.Usage, ec.Code)
		}
		assert.ErrorContains(t, err, "cannot combine --token with --manual")
	})

	t.Run("usage token and browser", func(t *testing.T) {
		t.Parallel()
		_, err := runCLI(t, unitEnv(), "auth", "login", "--token", "t", "--browser")
		var ec *exit.Error
		if assert.ErrorAs(t, err, &ec) {
			assert.Equal(t, exit.Usage, ec.Code)
		}
		assert.ErrorContains(t, err, "cannot combine --token with --browser")
	})

	t.Run("usage token with unsupported scope", func(t *testing.T) {
		t.Parallel()
		_, err := runCLI(t, unitEnv(), "auth", "login", "--token", "t", "--scope", "invalid")
		var ec *exit.Error
		if assert.ErrorAs(t, err, &ec) {
			assert.Equal(t, exit.Usage, ec.Code)
		}
		assert.ErrorContains(t, err, "unsupported scope: invalid")
	})

	t.Run("usage unsupported scope", func(t *testing.T) {
		t.Parallel()
		_, err := runCLI(t, unitEnv(), "auth", "login", "--manual", "--scope", "manage_bot")
		var ec *exit.Error
		if assert.ErrorAs(t, err, &ec) {
			assert.Equal(t, exit.Usage, ec.Code)
		}
		assert.ErrorContains(t, err, "unsupported scope: manage_bot")
	})

	t.Run("usage manual without client id", func(t *testing.T) {
		t.Parallel()
		e := &config.Env{
			Store:    auth.NewMockStore(gomock.NewController(t)),
			Sessions: auth.NewMockSessionStore(gomock.NewController(t)),
		}
		_, err := runCLI(t, e, "auth", "login", "--manual")
		var ec *exit.Error
		if assert.ErrorAs(t, err, &ec) {
			assert.Equal(t, exit.Usage, ec.Code)
		}
		assert.ErrorContains(t, err, "client ID is not configured")
	})
}

func TestAuthComplete(t *testing.T) {
	t.Parallel()

	newEnv := func(t *testing.T) *config.Env {
		t.Helper()
		return &config.Env{
			Store:    auth.NewMockStore(gomock.NewController(t)),
			Sessions: auth.NewMockSessionStore(gomock.NewController(t)),
		}
	}

	t.Run("usage empty", func(t *testing.T) {
		t.Parallel()
		_, err := runCLI(t, newEnv(t), "auth", "complete", "")
		var ec *exit.Error
		if assert.ErrorAs(t, err, &ec) {
			assert.Equal(t, exit.Usage, ec.Code)
		}
		assert.ErrorContains(t, err, "no code in the callback")
	})

	t.Run("usage garbage", func(t *testing.T) {
		t.Parallel()
		_, err := runCLI(t, newEnv(t), "auth", "complete", "%%bad")
		var ec *exit.Error
		if assert.ErrorAs(t, err, &ec) {
			assert.Equal(t, exit.Usage, ec.Code)
		}
		assert.ErrorContains(t, err, "neither a URL nor a query string")
	})

	t.Run("usage no code", func(t *testing.T) {
		t.Parallel()
		_, err := runCLI(t, newEnv(t), "auth", "complete", "https://q.trap.jp/callback?state=s")
		var ec *exit.Error
		if assert.ErrorAs(t, err, &ec) {
			assert.Equal(t, exit.Usage, ec.Code)
		}
		assert.ErrorContains(t, err, "no code in the callback")
	})

	t.Run("state mismatch", func(t *testing.T) {
		t.Parallel()
		mp := auth.NewMockSessionStore(gomock.NewController(t))
		mp.EXPECT().Load(gomock.Any()).DoAndReturn(
			func(time.Time) (optional.Option[auth.ManualSession], error) {
				return optional.Some(
					auth.ManualSession{Verifier: "v", State: "right"},
				), nil
			},
		).Times(1)
		ms := auth.NewMockStore(gomock.NewController(t))

		e := &config.Env{Store: ms, Sessions: mp}
		_, err := runCLI(
			t, e, "auth", "complete",
			"https://q.trap.jp/callback?code=abc&state=wrong",
		)
		var ec *exit.Error
		if assert.ErrorAs(t, err, &ec) {
			assert.Equal(t, exit.General, ec.Code)
		}
		assert.ErrorContains(t, err, "state mismatch")
	})

	t.Run("no pending login", func(t *testing.T) {
		t.Parallel()
		mp := auth.NewMockSessionStore(gomock.NewController(t))
		mp.EXPECT().Load(gomock.Any()).Return(optional.None[auth.ManualSession](), nil).Times(1)

		e := &config.Env{Store: auth.NewMockStore(gomock.NewController(t)), Sessions: mp}
		_, err := runCLI(
			t, e, "auth", "complete",
			"https://q.trap.jp/callback?code=abc&state=s",
		)
		var ec *exit.Error
		if assert.ErrorAs(t, err, &ec) {
			assert.Equal(t, exit.AuthRequired, ec.Code)
		}
		assert.ErrorContains(t, err, "no pending manual login")
	})
}
