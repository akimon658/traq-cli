package cli

import (
	"errors"
	"strings"
	"time"

	"github.com/moznion/go-optional"
)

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
