package cli

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"uuid"

	"github.com/moznion/go-optional"

	"github.com/akimon658/traq-cli/internal/domain/auth"
	"github.com/akimon658/traq-cli/internal/domain/traq"
)

// uuidFlag は UUID フラグを解釈する pflag.Value 実装。
type uuidFlag struct {
	opt optional.Option[uuid.UUID]
}

func (f *uuidFlag) String() string {
	id, err := f.opt.Take()
	if err != nil {
		return ""
	}
	return id.String()
}

func (f *uuidFlag) Set(value string) error {
	if value == "" {
		f.opt = optional.None[uuid.UUID]()
		return nil
	}
	id, err := uuid.Parse(value)
	if err != nil {
		return fmt.Errorf("invalid UUID: %w", err)
	}
	f.opt = optional.Some(id)
	return nil
}

func (f *uuidFlag) Type() string {
	return "uuid"
}

// orderFlag は traq.Order フラグを解釈する pflag.Value 実装。
type orderFlag struct {
	order traq.Order
}

func (f *orderFlag) String() string {
	return f.order.String()
}

func (f *orderFlag) Set(value string) error {
	var order traq.Order
	if err := order.UnmarshalText([]byte(value)); err != nil {
		return err
	}
	f.order = order
	return nil
}

func (f *orderFlag) Type() string {
	return "order"
}

// searchSortFlag は traq.SearchSort フラグを解釈する pflag.Value 実装。
type searchSortFlag struct {
	sort traq.SearchSort
}

func (f *searchSortFlag) String() string {
	return f.sort.String()
}

func (f *searchSortFlag) Set(value string) error {
	var sort traq.SearchSort
	if err := sort.UnmarshalText([]byte(value)); err != nil {
		return err
	}
	f.sort = sort
	return nil
}

func (f *searchSortFlag) Type() string {
	return "sort"
}

// scopesFlag は OAuth2 スコープフラグを解釈する pflag.Value 実装。
type scopesFlag struct {
	scopes []auth.Scope
}

func (f *scopesFlag) String() string {
	return auth.FormatScopes(f.scopes, ",")
}

func (f *scopesFlag) Set(value string) error {
	parsed, err := auth.ParseScopes(value)
	if err != nil {
		return err
	}
	f.scopes = auth.NormalizeScopes(parsed)
	return nil
}

func (f *scopesFlag) Type() string {
	return "scopes"
}

// timeFlag は日時フラグを解釈する pflag.Value 実装。
type timeFlag struct {
	opt optional.Option[time.Time]
}

func (f *timeFlag) String() string {
	t, err := f.opt.Take()
	if err != nil {
		return ""
	}
	return t.Format(time.RFC3339Nano)
}

func (f *timeFlag) Set(value string) error {
	t, err := parseTime(value)
	if err != nil {
		return err
	}
	f.opt = optional.Some(t)
	return nil
}

func (f *timeFlag) Type() string {
	return "datetime"
}

var (
	errInvalidTime = errors.New(
		"expected RFC3339, YYYY-MM-DD[T ]HH:MM[:SS], or YYYY-MM-DD (e.g. 2026-01-02T15:04:05+09:00, 2026-01-02 15:04, 2026-01-02)",
	)

	tzTimeLayouts = []string{
		time.RFC3339Nano,
		"2006-01-02 15:04:05.999999999Z07:00",
		"2006-01-02T15:04Z07:00",
		"2006-01-02 15:04Z07:00",
	}
	localTimeLayouts = []string{
		"2006-01-02T15:04:05.999999999",
		"2006-01-02 15:04:05.999999999",
		"2006-01-02T15:04",
		"2006-01-02 15:04",
		time.DateOnly,
	}
)

// parseTime は日時文字列を time.Time に変換する。
// タイムゾーン省略時は time.Local、日付のみは 00:00:00 として解釈する。
func parseTime(value string) (time.Time, error) {
	s := strings.TrimSpace(value)
	if s == "" {
		return time.Time{}, errInvalidTime
	}
	for _, layout := range tzTimeLayouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		}
	}
	for _, layout := range localTimeLayouts {
		if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
			return t, nil
		}
	}
	return time.Time{}, errInvalidTime
}
