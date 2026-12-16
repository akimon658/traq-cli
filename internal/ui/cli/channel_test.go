package cli

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	gotraq "github.com/traPtitech/go-traq"
	"go.uber.org/mock/gomock"

	"github.com/akimon658/traq-cli/internal/domain/traq"
	"github.com/akimon658/traq-cli/internal/foundation/exit"
)

func TestChannelUnread(t *testing.T) {
	t.Parallel()

	t.Run("ok empty", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().GetMyUnreadChannels(gomock.Any()).Return([]gotraq.UnreadChannel{}, nil)

		_, err := runCLIWithResolver(
			t, unitEnv(), stubResolve(mc, nil), "channel", "unread",
		)
		require.NoError(t, err)
	})

	t.Run("fetch failure propagates", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().GetMyUnreadChannels(gomock.Any()).Return(nil, errors.New("unreads failed"))

		_, err := runCLIWithResolver(
			t, unitEnv(), stubResolve(mc, nil), "channel", "unread",
		)
		require.Error(t, err)
	})
}

func TestChannelList(t *testing.T) {
	t.Parallel()

	channelList := &gotraq.ChannelList{
		Public: []gotraq.Channel{
			{Id: "11111111-1111-1111-1111-111111111111", Name: "a"},
		},
	}

	t.Run("root", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().GetChannels(gomock.Any(), false).Return(channelList, nil)

		_, err := runCLIWithResolver(
			t, unitEnv(), stubResolve(mc, nil), "channel", "list",
		)
		require.NoError(t, err)
	})

	t.Run("target", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().GetChannels(gomock.Any(), false).Return(channelList, nil)

		_, err := runCLIWithResolver(
			t, unitEnv(), stubResolve(mc, nil), "channel", "list", "#a",
		)
		require.NoError(t, err)
	})

	t.Run("expand", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().GetChannels(gomock.Any(), false).Return(channelList, nil)

		_, err := runCLIWithResolver(
			t, unitEnv(), stubResolve(mc, nil), "channel", "list", "--expand",
		)
		require.NoError(t, err)
	})

	t.Run("include archived", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().GetChannels(gomock.Any(), false).Return(channelList, nil)

		_, err := runCLIWithResolver(
			t, unitEnv(), stubResolve(mc, nil), "channel", "list", "--include-archived",
		)
		require.NoError(t, err)
	})

	t.Run("fetch failure propagates", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().GetChannels(gomock.Any(), false).
			Return(nil, errors.New("channels failed"))

		_, err := runCLIWithResolver(
			t, unitEnv(), stubResolve(mc, nil), "channel", "list",
		)
		require.Error(t, err)
	})

	t.Run("not found is general error", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().GetChannels(gomock.Any(), false).Return(channelList, nil)

		_, err := runCLIWithResolver(
			t, unitEnv(), stubResolve(mc, nil), "channel", "list", "#nope",
		)
		require.Error(t, err)
		var ec *exit.Error
		require.ErrorAs(t, err, &ec)
		assert.Equal(t, exit.General, ec.Code)
	})
}
