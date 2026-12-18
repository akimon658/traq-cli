package message

import (
	"errors"
	"testing"
	"uuid"

	"github.com/stretchr/testify/assert"
	gotraq "github.com/traPtitech/go-traq"
	"go.uber.org/mock/gomock"

	"github.com/akimon658/traq-cli/internal/domain/traq"
	"github.com/akimon658/traq-cli/internal/foundation/exit"
)

func TestService_Send(t *testing.T) {
	t.Parallel()

	channelID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	msg := &gotraq.Message{Id: "m1", ChannelId: channelID.String(), Content: "hello"}

	t.Run("ok by channel path", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().ResolveChannelID(gomock.Any(), "#general").Return(channelID, nil)
		mc.EXPECT().PostMessage(gomock.Any(), channelID, "hello").Return(msg, nil)

		res, err := NewService(mc).Send(t.Context(), "#general", "hello")
		assert.NoError(t, err)
		assert.Equal(t, "hello", res.Msg.Content)
	})

	t.Run("ok by channel uuid", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().ResolveChannelID(gomock.Any(), channelID.String()).Return(channelID, nil)
		mc.EXPECT().PostMessage(gomock.Any(), channelID, "hello").Return(msg, nil)

		_, err := NewService(mc).Send(t.Context(), channelID.String(), "hello")
		assert.NoError(t, err)
	})

	t.Run("channel not found", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().ResolveChannelID(gomock.Any(), "#does-not-exist").
			Return(uuid.Nil(), exit.Generalf("channel not found: %s", "#does-not-exist"))

		_, err := NewService(mc).Send(t.Context(), "#does-not-exist", "hello")
		var ec *exit.Error
		if assert.ErrorAs(t, err, &ec) {
			assert.Equal(t, exit.General, ec.Code)
		}
		assert.ErrorContains(t, err, "channel not found")
	})

	t.Run("post failure propagates", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().ResolveChannelID(gomock.Any(), "#general").Return(channelID, nil)
		mc.EXPECT().PostMessage(gomock.Any(), channelID, "hello").
			Return(nil, errors.New("post failed"))

		_, err := NewService(mc).Send(t.Context(), "#general", "hello")
		assert.Error(t, err)
	})
}
