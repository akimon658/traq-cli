package channel

import (
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	gotraq "github.com/traPtitech/go-traq"
	"go.uber.org/mock/gomock"

	"github.com/akimon658/traq-cli/internal/domain/traq"
	"github.com/akimon658/traq-cli/internal/foundation/exit"
)

const (
	listIDA       = "11111111-1111-1111-1111-111111111111"
	listIDB       = "22222222-2222-2222-2222-222222222222"
	listIDC       = "33333333-3333-3333-3333-333333333333"
	listIDAB      = "44444444-4444-4444-4444-444444444444"
	listIDArch    = "55555555-5555-5555-5555-555555555555"
	listIDSub     = "66666666-6666-6666-6666-666666666666"
	listIDKept    = "77777777-7777-7777-7777-777777777777"
	listIDUnknown = "99999999-9999-9999-9999-999999999999"
	listIDDM      = "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"
)

func listChannel(
	id, name string,
	parent *string,
	archived bool,
) gotraq.Channel {
	ch := gotraq.Channel{Id: id, Name: name, Archived: archived}
	if parent != nil {
		ch.ParentId = *gotraq.NewNullableString(parent)
	}
	return ch
}

func listFixture() *gotraq.ChannelList {
	rootA := listIDA
	childB := listIDB
	arch := listIDArch
	return &gotraq.ChannelList{
		Public: []gotraq.Channel{
			listChannel(listIDA, "a", nil, false),
			listChannel(listIDB, "b", &rootA, false),
			listChannel(listIDC, "c", &childB, false),
			listChannel(listIDAB, "a-b", nil, false),
			listChannel(listIDArch, "arch", nil, true),
			listChannel(listIDSub, "sub", &arch, true),
			listChannel(listIDKept, "kept", &arch, false),
		},
		Dm: []gotraq.DMChannel{{Id: listIDDM, UserId: "u1"}},
	}
}

func listPaths(items []ListItem) []string {
	paths := make([]string, 0, len(items))
	for _, item := range items {
		paths = append(paths, item.Path)
	}
	return paths
}

func TestService_List(t *testing.T) {
	t.Parallel()

	t.Run("root direct children only", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().GetChannels(gomock.Any(), false).Return(listFixture(), nil)

		items, err := NewService(mc).List(t.Context(), ListOptions{})
		require.NoError(t, err)
		assert.Equal(t, []string{"#a", "#a-b"}, listPaths(items))
	})

	t.Run("root expand keeps hierarchy", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().GetChannels(gomock.Any(), false).Return(listFixture(), nil)

		items, err := NewService(mc).List(t.Context(), ListOptions{Expand: true})
		require.NoError(t, err)
		assert.Equal(t, []string{"#a", "#a/b", "#a/b/c", "#a-b"}, listPaths(items))
	})

	t.Run("root aliases", func(t *testing.T) {
		t.Parallel()
		for _, target := range []string{"", "#", "/", "#/"} {
			t.Run("target="+target, func(t *testing.T) {
				t.Parallel()
				mc := traq.NewMockClient(gomock.NewController(t))
				mc.EXPECT().GetChannels(gomock.Any(), false).Return(listFixture(), nil)

				items, err := NewService(mc).List(t.Context(), ListOptions{Target: target})
				require.NoError(t, err)
				assert.Equal(t, []string{"#a", "#a-b"}, listPaths(items))
			})
		}
	})

	t.Run("target path variants", func(t *testing.T) {
		t.Parallel()
		for _, target := range []string{"#a", "a", "a/", "#A", "#a/"} {
			t.Run("target="+target, func(t *testing.T) {
				t.Parallel()
				mc := traq.NewMockClient(gomock.NewController(t))
				mc.EXPECT().GetChannels(gomock.Any(), false).Return(listFixture(), nil)

				items, err := NewService(mc).
					List(t.Context(), ListOptions{Target: target})
				require.NoError(t, err)
				assert.Equal(t, []string{"#a/b"}, listPaths(items))
			})
		}
	})

	t.Run("target path expand", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().GetChannels(gomock.Any(), false).Return(listFixture(), nil)

		items, err := NewService(mc).
			List(t.Context(), ListOptions{Target: "#a", Expand: true})
		require.NoError(t, err)
		assert.Equal(t, []string{"#a/b", "#a/b/c"}, listPaths(items))
	})

	t.Run("target uuid", func(t *testing.T) {
		t.Parallel()
		for _, target := range []string{listIDA, strings.ToUpper(listIDA)} {
			t.Run("target="+target, func(t *testing.T) {
				t.Parallel()
				mc := traq.NewMockClient(gomock.NewController(t))
				mc.EXPECT().GetChannels(gomock.Any(), false).Return(listFixture(), nil)

				items, err := NewService(mc).
					List(t.Context(), ListOptions{Target: target})
				require.NoError(t, err)
				assert.Equal(t, []string{"#a/b"}, listPaths(items))
			})
		}
	})

	t.Run("target uuid expand", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().GetChannels(gomock.Any(), false).Return(listFixture(), nil)

		items, err := NewService(mc).
			List(t.Context(), ListOptions{Target: listIDA, Expand: true})
		require.NoError(t, err)
		assert.Equal(t, []string{"#a/b", "#a/b/c"}, listPaths(items))
	})

	t.Run("active parent mixes active and archived children", func(t *testing.T) {
		t.Parallel()
		parent := listIDA
		newMixed := func() *gotraq.ChannelList {
			return &gotraq.ChannelList{
				Public: []gotraq.Channel{
					listChannel(listIDA, "p", nil, false),
					listChannel(listIDB, "active", &parent, false),
					listChannel(listIDC, "archived", &parent, true),
				},
			}
		}

		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().GetChannels(gomock.Any(), false).Return(newMixed(), nil)

		items, err := NewService(mc).
			List(t.Context(), ListOptions{Target: "#p"})
		require.NoError(t, err)
		assert.Equal(t, []string{"#p/active"}, listPaths(items))

		mc = traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().GetChannels(gomock.Any(), false).Return(newMixed(), nil)

		items, err = NewService(mc).List(
			t.Context(),
			ListOptions{Target: "#p", IncludeArchived: true},
		)
		require.NoError(t, err)
		assert.Equal(t, []string{"#p/active", "#p/archived"}, listPaths(items))
	})

	t.Run("archived target excluded by default", func(t *testing.T) {
		t.Parallel()
		for _, expand := range []bool{false, true} {
			mc := traq.NewMockClient(gomock.NewController(t))
			mc.EXPECT().GetChannels(gomock.Any(), false).Return(listFixture(), nil)

			items, err := NewService(mc).List(
				t.Context(),
				ListOptions{Target: "#arch", Expand: expand},
			)
			require.NoError(t, err)
			assert.Empty(t, items)
		}
	})

	t.Run("archived included with flag", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().GetChannels(gomock.Any(), false).Return(listFixture(), nil)

		items, err := NewService(mc).List(
			t.Context(),
			ListOptions{Target: "#arch", IncludeArchived: true},
		)
		require.NoError(t, err)
		assert.Equal(t, []string{"#arch/kept", "#arch/sub"}, listPaths(items))
	})

	t.Run("root include archived", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().GetChannels(gomock.Any(), false).Return(listFixture(), nil)

		items, err := NewService(mc).
			List(t.Context(), ListOptions{IncludeArchived: true})
		require.NoError(t, err)
		assert.Equal(t, []string{"#a", "#a-b", "#arch"}, listPaths(items))
	})

	t.Run("root expand include archived", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().GetChannels(gomock.Any(), false).Return(listFixture(), nil)

		items, err := NewService(mc).
			List(t.Context(), ListOptions{Expand: true, IncludeArchived: true})
		require.NoError(t, err)
		assert.Equal(
			t,
			[]string{"#a", "#a/b", "#a/b/c", "#a-b", "#arch", "#arch/kept", "#arch/sub"},
			listPaths(items),
		)
	})

	t.Run("multi-segment path is case insensitive", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().GetChannels(gomock.Any(), false).Return(listFixture(), nil)

		items, err := NewService(mc).
			List(t.Context(), ListOptions{Target: "#A/B"})
		require.NoError(t, err)
		assert.Equal(t, []string{"#a/b/c"}, listPaths(items))
	})

	t.Run("invalid path forms are not found", func(t *testing.T) {
		t.Parallel()
		for _, target := range []string{"/a", "#/a", "a//", "//"} {
			t.Run("target="+target, func(t *testing.T) {
				t.Parallel()
				mc := traq.NewMockClient(gomock.NewController(t))
				mc.EXPECT().GetChannels(gomock.Any(), false).Return(listFixture(), nil)

				_, err := NewService(mc).
					List(t.Context(), ListOptions{Target: target})
				require.Error(t, err)
				var ec *exit.Error
				require.ErrorAs(t, err, &ec)
				assert.Equal(t, exit.General, ec.Code)
			})
		}
	})

	t.Run("orphan channel is excluded", func(t *testing.T) {
		t.Parallel()
		unknown := listIDUnknown
		newOrphan := func() *gotraq.ChannelList {
			return &gotraq.ChannelList{
				Public: []gotraq.Channel{
					listChannel(listIDA, "a", nil, false),
					listChannel(listIDB, "orphan", &unknown, false),
				},
			}
		}
		for _, expand := range []bool{false, true} {
			mc := traq.NewMockClient(gomock.NewController(t))
			mc.EXPECT().GetChannels(gomock.Any(), false).Return(newOrphan(), nil)

			items, err := NewService(mc).
				List(t.Context(), ListOptions{Expand: expand})
			require.NoError(t, err)
			assert.Equal(t, []string{"#a"}, listPaths(items))
		}
	})

	t.Run("leaf channel has no children", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().GetChannels(gomock.Any(), false).Return(listFixture(), nil)

		items, err := NewService(mc).
			List(t.Context(), ListOptions{Target: "#a/b/c"})
		require.NoError(t, err)
		assert.Empty(t, items)
	})

	t.Run("target not found", func(t *testing.T) {
		t.Parallel()
		for _, target := range []string{"#nope", listIDUnknown, "///", listIDDM} {
			t.Run("target="+target, func(t *testing.T) {
				t.Parallel()
				mc := traq.NewMockClient(gomock.NewController(t))
				mc.EXPECT().GetChannels(gomock.Any(), false).Return(listFixture(), nil)

				_, err := NewService(mc).
					List(t.Context(), ListOptions{Target: target})
				require.Error(t, err)
				var ec *exit.Error
				require.ErrorAs(t, err, &ec)
				assert.Equal(t, exit.General, ec.Code)
			})
		}
	})

	t.Run("fetch failure propagates", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().GetChannels(gomock.Any(), false).
			Return(nil, errors.New("channels failed"))

		_, err := NewService(mc).List(t.Context(), ListOptions{})
		require.Error(t, err)
	})

	t.Run("nil list is empty", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().GetChannels(gomock.Any(), false).Return(nil, nil)

		items, err := NewService(mc).List(t.Context(), ListOptions{})
		require.NoError(t, err)
		assert.Empty(t, items)
	})

	t.Run("non-nil list with nil public is empty", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().GetChannels(gomock.Any(), false).
			Return(&gotraq.ChannelList{}, nil)

		items, err := NewService(mc).List(t.Context(), ListOptions{})
		require.NoError(t, err)
		assert.Empty(t, items)
	})

	t.Run("nil list target not found", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().GetChannels(gomock.Any(), false).Return(nil, nil)

		_, err := NewService(mc).List(t.Context(), ListOptions{Target: "#a"})
		require.Error(t, err)
		var ec *exit.Error
		require.ErrorAs(t, err, &ec)
		assert.Equal(t, exit.General, ec.Code)
	})

	t.Run("cyclic parent is safe", func(t *testing.T) {
		t.Parallel()
		idX := "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"
		idY := "cccccccc-cccc-cccc-cccc-cccccccccccc"
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().GetChannels(gomock.Any(), false).Return(&gotraq.ChannelList{
			Public: []gotraq.Channel{
				listChannel(listIDA, "a", nil, false),
				listChannel(idX, "x", &idY, false),
				listChannel(idY, "y", &idX, false),
			},
		}, nil)

		items, err := NewService(mc).List(t.Context(), ListOptions{Expand: true})
		require.NoError(t, err)
		assert.Equal(t, []string{"#a"}, listPaths(items))
	})

	t.Run("self parent is safe", func(t *testing.T) {
		t.Parallel()
		idZ := "dddddddd-dddd-dddd-dddd-dddddddddddd"
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().GetChannels(gomock.Any(), false).Return(&gotraq.ChannelList{
			Public: []gotraq.Channel{
				listChannel(idZ, "z", &idZ, false),
			},
		}, nil)

		items, err := NewService(mc).List(t.Context(), ListOptions{Expand: true})
		require.NoError(t, err)
		assert.Empty(t, items)
	})

	t.Run("sibling sorting and tie breaking", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().GetChannels(gomock.Any(), false).Return(&gotraq.ChannelList{
			Public: []gotraq.Channel{
				listChannel(listIDA, "Beta", nil, false),
				listChannel(listIDB, "alpha", nil, false),
				listChannel(listIDC, "foo", nil, false),
				listChannel(listIDAB, "Foo", nil, false),
				listChannel(listIDSub, "same", nil, false),
				listChannel(listIDKept, "same", nil, false),
			},
		}, nil)

		items, err := NewService(mc).List(t.Context(), ListOptions{})
		require.NoError(t, err)
		require.Len(t, items, 6)
		assert.Equal(
			t,
			[]string{"#alpha", "#Beta", "#Foo", "#foo", "#same", "#same"},
			listPaths(items),
		)
		// 同名は ID 順
		assert.Equal(t, listIDSub, items[4].ID)
		assert.Equal(t, listIDKept, items[5].ID)
	})
}
