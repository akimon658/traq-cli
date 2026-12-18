package traq

import (
	"context"
	"errors"

	"github.com/akimon658/traq-cli/internal/domain/auth"
	"github.com/akimon658/traq-cli/internal/foundation/exit"
)

// Logout は保存済みトークンを失効・削除する。
// OAuth ならサーバー側の revoke を試み、失敗時は警告として返す (削除は続行する)。
// 戻り値 (warning) が nil でなければ呼び出し元が標準エラーに出すこと。
func (s *Service) Logout(ctx context.Context) (warning, err error) {
	loaded, err := s.store.Load()
	if err != nil {
		return nil, err
	}
	st, err := loaded.Take()
	if err != nil {
		return nil, exit.AuthRequiredError(
			errors.New("not authenticated: run 'traq auth login' first"),
		)
	}
	stored := st.Token
	if m, err := stored.Method.Take(); err == nil && m == auth.MethodOAuth {
		if rerr := Revoke(ctx, stored.OriginOr(s.origin), stored.AccessToken); rerr != nil {
			warning = rerr
		}
	}
	if _, err := s.store.Delete(); err != nil {
		return warning, err
	}
	return warning, nil
}
