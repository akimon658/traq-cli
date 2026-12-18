package credential

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/moznion/go-optional"
	"github.com/zalando/go-keyring"

	"github.com/akimon658/traq-cli/internal/domain/auth"
)

//go:generate go tool mockgen -destination=mock_keyring.go -package=credential github.com/zalando/go-keyring Keyring

const (
	storeService = "traq-cli"
	storeItem    = "default"
)

const (
	credentialsDirPerm  = 0o700
	credentialsFilePerm = 0o600
)

type osKeyring struct{}

func (osKeyring) Set(service, user, password string) error {
	return keyring.Set(service, user, password)
}

func (osKeyring) Get(service, user string) (string, error) {
	return keyring.Get(service, user)
}

func (osKeyring) Delete(service, user string) error {
	return keyring.Delete(service, user)
}

func (osKeyring) DeleteAll(service string) error {
	return keyring.DeleteAll(service)
}

func NewDefaultStore() auth.Store {
	return defaultStore{
		keyring:       osKeyring{},
		userConfigDir: os.UserConfigDir,
	}
}

type defaultStore struct {
	keyring       keyring.Keyring
	userConfigDir func() (string, error)
}

func (s defaultStore) filePath() (string, error) {
	dir, err := s.userConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "traq-cli", "credentials"), nil
}

func parseToken(data []byte) (auth.Token, error) {
	var t auth.Token
	if err := json.Unmarshal(data, &t); err != nil {
		return auth.Token{}, err
	}
	if t.AccessToken == "" {
		return auth.Token{}, errors.New(
			"stored credentials are broken; run 'traq auth login' again",
		)
	}
	return t, nil
}

func (s defaultStore) Save(t auth.Token) (auth.Source, error) {
	data, err := json.Marshal(t)
	if err != nil {
		return 0, err
	}
	if err := s.keyring.Set(storeService, storeItem, string(data)); err == nil {
		if path, ferr := s.filePath(); ferr == nil {
			_ = os.Remove(path)
		}
		return auth.SourceKeychain, nil
	}
	path, err := s.filePath()
	if err != nil {
		return 0, err
	}
	if err := os.MkdirAll(filepath.Dir(path), credentialsDirPerm); err != nil {
		return 0, err
	}
	if err := os.WriteFile(path, data, credentialsFilePerm); err != nil {
		return 0, err
	}
	return auth.SourceFile, nil
}

func (s defaultStore) Load() (optional.Option[auth.StoredToken], error) {
	if raw, err := s.keyring.Get(storeService, storeItem); err == nil {
		t, perr := parseToken([]byte(raw))
		if perr != nil {
			return optional.None[auth.StoredToken](), perr
		}
		return optional.Some(auth.StoredToken{Token: t, Source: auth.SourceKeychain}), nil
	}
	path, err := s.filePath()
	if err != nil {
		return optional.None[auth.StoredToken](), err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return optional.None[auth.StoredToken](), nil
		}
		return optional.None[auth.StoredToken](), err
	}
	t, err := parseToken(data)
	if err != nil {
		return optional.None[auth.StoredToken](), err
	}
	return optional.Some(auth.StoredToken{Token: t, Source: auth.SourceFile}), nil
}

func (s defaultStore) Delete() (bool, error) {
	found := false
	var keyringErr error
	switch rerr := s.keyring.Delete(storeService, storeItem); {
	case rerr == nil:
		found = true
	case errors.Is(rerr, keyring.ErrNotFound), errors.Is(rerr, keyring.ErrUnsupportedPlatform):
	default:
		keyringErr = rerr
	}
	path, err := s.filePath()
	if err != nil {
		return found, errors.Join(keyringErr, err)
	}
	var fileErr error
	switch rerr := os.Remove(path); {
	case rerr == nil:
		found = true
	case errors.Is(rerr, os.ErrNotExist):
	default:
		fileErr = rerr
	}
	return found, errors.Join(keyringErr, fileErr)
}
