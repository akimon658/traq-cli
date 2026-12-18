package auth

import "github.com/moznion/go-optional"

//go:generate go tool mockgen -destination=mock_store.go -package=auth github.com/akimon658/traq-cli/internal/domain/auth Store

// StoredToken は保存先から読み込んだトークンとその出所を束ねる。
type StoredToken struct {
	Token  Token
	Source Source
}

type Store interface {
	Save(t Token) (Source, error)
	Load() (optional.Option[StoredToken], error)
	Delete() (bool, error)
}
