package message

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/akimon658/traq-cli/internal/foundation/exit"
)

func TestValidateMessageID(t *testing.T) {
	t.Parallel()

	assert.NoError(t, ValidateMessageID("33333333-3333-3333-3333-333333333333"))
	err := ValidateMessageID("not-a-uuid")
	var ec *exit.Error
	if assert.ErrorAs(t, err, &ec) {
		assert.Equal(t, exit.Usage, ec.Code)
	}
}
