package credential

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/moznion/go-optional"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zalando/go-keyring"
	"go.uber.org/mock/gomock"

	"github.com/akimon658/traq-cli/internal/domain/auth"
)

func testStore(t *testing.T, kr keyring.Keyring) defaultStore {
	t.Helper()
	dir := t.TempDir()
	return defaultStore{
		keyring: kr,
		userConfigDir: func() (string, error) {
			return dir, nil
		},
	}
}

func testToken() auth.Token {
	return auth.Token{
		Method:       optional.Some(auth.MethodOAuth),
		AccessToken:  "test-access-token",
		RefreshToken: "test-refresh-token",
		Scope:        []auth.Scope{auth.ScopeRead, auth.ScopeWrite},
		Origin:       "https://q.trap.jp",
		UserID:       "00000000-0000-0000-0000-000000000000",
		UserName:     "akimo",
		UserBot:      true,
		IssuedAt:     time.Now(),
		ExpiresAt:    time.Now().Add(24 * time.Hour),
	}
}

func assertRoundTrip(
	t *testing.T,
	s defaultStore,
	wantSource auth.Source,
	verify func(t *testing.T),
) {
	t.Helper()
	orig := testToken()
	venue, err := s.Save(orig)
	assert.NoError(t, err)
	assert.Equal(t, wantSource, venue)

	t.Cleanup(func() {
		_, err := s.Delete()
		assert.NoError(t, err, "failed to clean up")
	})

	loadedOpt, err := s.Load()
	assert.NoError(t, err)
	loaded, err := loadedOpt.Take()
	if assert.NoError(t, err, "token not found after save") {
		assert.Equal(t, wantSource, loaded.Source)
		loadedToken := loaded.Token
		checks := []struct {
			name string
			got  any
			want any
		}{
			{"method", loadedToken.Method, orig.Method},
			{"accessToken", loadedToken.AccessToken, orig.AccessToken},
			{"refreshToken", loadedToken.RefreshToken, orig.RefreshToken},
			{"origin", loadedToken.Origin, orig.Origin},
			{"userId", loadedToken.UserID, orig.UserID},
			{"userName", loadedToken.UserName, orig.UserName},
			{"userBot", loadedToken.UserBot, orig.UserBot},
		}
		for _, c := range checks {
			assert.Equal(t, c.want, c.got, c.name)
		}
		assert.Equal(t, orig.Scope, loadedToken.Scope)
		assert.True(t, loadedToken.ExpiresAt.Equal(orig.ExpiresAt),
			"expiresAt = %v, want %v", loadedToken.ExpiresAt, orig.ExpiresAt)
	}

	_, err = s.Save(orig)
	assert.NoError(t, err)
	loaded2Opt, err := s.Load()
	assert.NoError(t, err)
	loaded2, err := loaded2Opt.Take()
	if assert.NoError(t, err, "reload failed") {
		assert.Equal(t, orig.AccessToken, loaded2.Token.AccessToken)
	}

	if verify != nil {
		verify(t)
	}

	foundAfterDelete, err := s.Delete()
	assert.NoError(t, err)
	assert.True(t, foundAfterDelete, "Delete should report the item was found")
	loadedAfterDelete, err := s.Load()
	assert.NoError(t, err)
	assert.True(t, loadedAfterDelete.IsNone(), "token should be gone after delete")
}

func TestDefaultStore(t *testing.T) {
	t.Parallel()

	t.Run("round trip via keyring", func(t *testing.T) {
		t.Parallel()
		kr := NewMockKeyring(gomock.NewController(t))
		var stored string
		var exists bool
		setItem := func(_, _, data string) error {
			stored = data
			exists = true
			return nil
		}
		getItem := func(_, _ string) (string, error) {
			if !exists {
				return "", keyring.ErrNotFound
			}
			return stored, nil
		}
		deleteItem := func(_, _ string) error {
			if !exists {
				return keyring.ErrNotFound
			}
			stored = ""
			exists = false
			return nil
		}
		gomock.InOrder(
			kr.EXPECT().Set(storeService, storeItem, gomock.Any()).DoAndReturn(setItem).Times(1),
			kr.EXPECT().Get(storeService, storeItem).DoAndReturn(getItem).Times(1),
			kr.EXPECT().Set(storeService, storeItem, gomock.Any()).DoAndReturn(setItem).Times(1),
			kr.EXPECT().Get(storeService, storeItem).DoAndReturn(getItem).Times(1),
			kr.EXPECT().Delete(storeService, storeItem).DoAndReturn(deleteItem).Times(1),
			kr.EXPECT().Get(storeService, storeItem).DoAndReturn(getItem).Times(1),
			kr.EXPECT().Delete(storeService, storeItem).DoAndReturn(deleteItem).Times(1),
		)
		s := testStore(t, kr)
		path, err := s.filePath()
		require.NoError(t, err)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), credentialsDirPerm))
		require.NoError(t, os.WriteFile(path, []byte("stale"), credentialsFilePerm))
		assertRoundTrip(t, s, auth.SourceKeychain, nil)
		_, err = os.Stat(path)
		assert.ErrorIs(t, err, os.ErrNotExist,
			"stale credentials file should be removed after keyring save")
	})

	t.Run("file fallback", func(t *testing.T) {
		t.Parallel()
		kr := NewMockKeyring(gomock.NewController(t))
		kr.EXPECT().
			Set(storeService, storeItem, gomock.Any()).
			Return(keyring.ErrUnsupportedPlatform).
			AnyTimes()
		kr.EXPECT().
			Get(storeService, storeItem).
			Return("", keyring.ErrUnsupportedPlatform).
			AnyTimes()
		kr.EXPECT().
			Delete(storeService, storeItem).
			Return(keyring.ErrUnsupportedPlatform).
			AnyTimes()
		s := testStore(t, kr)
		assertRoundTrip(t, s, auth.SourceFile, func(t *testing.T) {
			path, err := s.filePath()
			require.NoError(t, err)
			info, err := os.Stat(path)
			if assert.NoError(t, err) {
				assert.Equal(t, os.FileMode(credentialsFilePerm), info.Mode().Perm(),
					"credentials file permission")
			}
			dirInfo, err := os.Stat(filepath.Dir(path))
			if assert.NoError(t, err) {
				assert.Equal(t, os.FileMode(credentialsDirPerm), dirInfo.Mode().Perm(),
					"credentials dir permission")
			}
		})
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()
		kr := NewMockKeyring(gomock.NewController(t))
		gomock.InOrder(
			kr.EXPECT().Get(storeService, storeItem).Return("", keyring.ErrNotFound).Times(1),
			kr.EXPECT().Delete(storeService, storeItem).Return(keyring.ErrNotFound).Times(1),
		)
		s := testStore(t, kr)
		loaded, err := s.Load()
		assert.NoError(t, err)
		assert.True(t, loaded.IsNone(), "token should be absent when nothing is stored")
		foundAfterDelete, err := s.Delete()
		assert.NoError(t, err)
		assert.False(t, foundAfterDelete, "Delete should report not found when nothing is stored")
	})

	t.Run("load falls back to file on keyring error", func(t *testing.T) {
		t.Parallel()
		kr := NewMockKeyring(gomock.NewController(t))
		keyringErr := errors.New("dbus unavailable")
		kr.EXPECT().Get(storeService, storeItem).Return("", keyringErr).Times(2)
		s := testStore(t, kr)

		absent, err := s.Load()
		assert.NoError(t, err)
		assert.True(t, absent.IsNone())

		path, err := s.filePath()
		require.NoError(t, err)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), credentialsDirPerm))
		require.NoError(t, os.WriteFile(
			path,
			[]byte(`{"accessToken":"from-file"}`),
			credentialsFilePerm,
		))

		loadedOpt, err := s.Load()
		assert.NoError(t, err)
		loaded, err := loadedOpt.Take()
		if assert.NoError(t, err) {
			assert.Equal(t, auth.SourceFile, loaded.Source)
			assert.Equal(t, "from-file", loaded.Token.AccessToken)
		}
	})

	t.Run("broken credentials", func(t *testing.T) {
		t.Parallel()
		kr := NewMockKeyring(gomock.NewController(t))
		kr.EXPECT().Get(storeService, storeItem).Return("", keyring.ErrUnsupportedPlatform).Times(1)
		s := testStore(t, kr)
		path, err := s.filePath()
		require.NoError(t, err)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), credentialsDirPerm))
		require.NoError(t, os.WriteFile(path, []byte(`{"accessToken":""}`), credentialsFilePerm))
		_, err = s.Load()
		assert.Error(t, err, "Load should fail on broken credentials")
	})

	t.Run("unknown scope is rejected", func(t *testing.T) {
		t.Parallel()
		kr := NewMockKeyring(gomock.NewController(t))
		kr.EXPECT().Get(storeService, storeItem).Return("", keyring.ErrUnsupportedPlatform).Times(1)
		s := testStore(t, kr)
		path, err := s.filePath()
		require.NoError(t, err)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), credentialsDirPerm))
		require.NoError(t, os.WriteFile(
			path,
			[]byte(`{"accessToken":"t","scope":["manage_bot"]}`),
			credentialsFilePerm,
		))
		_, err = s.Load()
		assert.ErrorContains(t, err, "unsupported scope: manage_bot")
	})

	t.Run("keyring delete failure still deletes file", func(t *testing.T) {
		t.Parallel()
		kr := NewMockKeyring(gomock.NewController(t))
		keyringErr := errors.New("keyring delete failed")
		kr.EXPECT().Delete(storeService, storeItem).Return(keyringErr).Times(1)
		s := testStore(t, kr)
		path, err := s.filePath()
		require.NoError(t, err)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), credentialsDirPerm))
		require.NoError(t, os.WriteFile(
			path,
			[]byte(`{"accessToken":"stale-file"}`),
			credentialsFilePerm,
		))
		found, err := s.Delete()
		assert.ErrorIs(t, err, keyringErr)
		assert.True(t, found, "Delete should report found when file existed")
		_, statErr := os.Stat(path)
		assert.ErrorIs(t, statErr, os.ErrNotExist,
			"file should be deleted even when keyring deletion fails")
	})

	t.Run("keyring delete failure returns error when no file exists", func(t *testing.T) {
		t.Parallel()
		kr := NewMockKeyring(gomock.NewController(t))
		keyringErr := errors.New("keyring delete failed")
		kr.EXPECT().Delete(storeService, storeItem).Return(keyringErr).Times(1)
		s := testStore(t, kr)
		found, err := s.Delete()
		assert.ErrorIs(t, err, keyringErr)
		assert.False(t, found)
	})

	t.Run("delete joins keyring and file errors", func(t *testing.T) {
		t.Parallel()
		kr := NewMockKeyring(gomock.NewController(t))
		keyringErr := errors.New("keyring delete failed")
		filePathErr := errors.New("config dir unavailable")
		kr.EXPECT().Delete(storeService, storeItem).Return(keyringErr).Times(1)
		s := defaultStore{
			keyring: kr,
			userConfigDir: func() (string, error) {
				return "", filePathErr
			},
		}
		found, err := s.Delete()
		assert.Error(t, err)
		assert.ErrorIs(t, err, keyringErr)
		assert.ErrorIs(t, err, filePathErr)
		assert.False(t, found)
	})
}
