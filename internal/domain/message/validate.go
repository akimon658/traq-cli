package message

import (
	"github.com/akimon658/traq-cli/internal/foundation/exit"
)

// ValidateListOptions は list の入力を認証前に検証する。
// 認証エラーより使い方の誤りを優先するため、cli は ResolveToken の前に呼ぶこと。
func ValidateListOptions(opts ListOptions) error {
	if opts.Limit < 1 {
		return exit.Usagef("limit must be at least 1")
	}
	if opts.Offset < 0 {
		return exit.Usagef("offset must not be negative")
	}
	if !opts.Order.Valid() {
		return exit.Usagef(`order must be "asc" or "desc"`)
	}
	return nil
}

// ValidateSearchOptions は search の入力を認証前に検証する。
func ValidateSearchOptions(word string, opts SearchOptions) error {
	_ = word
	if opts.Limit < 1 || opts.Limit > MaxSearchLimit {
		return exit.Usagef("limit must be between 1 and %d", MaxSearchLimit)
	}
	if opts.Offset < 0 || opts.Offset > MaxSearchOffset {
		return exit.Usagef("offset must be between 0 and %d", MaxSearchOffset)
	}
	if !opts.Sort.Valid() {
		return exit.Usagef(`sort must be "created" or "updated"`)
	}
	if !opts.Order.Valid() {
		return exit.Usagef(`order must be "asc" or "desc"`)
	}
	return nil
}
