package traq

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/go-traq"
)

func TestBuildPathMap(t *testing.T) {
	t.Parallel()
	parentID := "p1"
	list := &traq.ChannelList{
		Public: []traq.Channel{
			{Id: "p1", Name: "general"},
			{Id: "c1", Name: "sub", ParentId: *traq.NewNullableString(&parentID)},
		},
	}
	m := BuildPathMap(list)
	assert.Equal(t, "#general", m["p1"])
	assert.Equal(t, "#general/sub", m["c1"])
}

func TestFormatChannelLabel(t *testing.T) {
	t.Parallel()
	parentID := "p1"
	list := &traq.ChannelList{
		Public: []traq.Channel{
			{Id: "p1", Name: "general"},
			{Id: "c1", Name: "sub", ParentId: *traq.NewNullableString(&parentID)},
		},
		Dm: []traq.DMChannel{
			{Id: "dm1", UserId: "u1"},
			{Id: "dm2", UserId: "u-missing"},
		},
	}
	userNames := map[string]string{"u1": "alice"}

	assert.Equal(t, "#general", FormatChannelLabel(list, userNames, "p1"))
	assert.Equal(t, "#general/sub", FormatChannelLabel(list, userNames, "c1"))
	assert.Equal(t, "@alice", FormatChannelLabel(list, userNames, "dm1"))
	assert.Equal(
		t,
		"(ユーザー解決失敗 id:u-missing)",
		FormatChannelLabel(list, userNames, "dm2"),
	)
	assert.Equal(t, "unknown-id", FormatChannelLabel(list, userNames, "unknown-id"))
	assert.Equal(t, "unknown-id", FormatChannelLabel(nil, userNames, "unknown-id"))
}

func TestFindByPath(t *testing.T) {
	t.Parallel()
	teamID := "t1"
	list := &traq.ChannelList{
		Public: []traq.Channel{
			{Id: "p1", Name: "general"},
			{Id: "t1", Name: "Team"},
			{Id: "c1", Name: "SysAd", ParentId: *traq.NewNullableString(&teamID)},
		},
	}
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{name: "exact", input: "general", want: "p1"},
		{name: "exact with hash", input: "#general", want: "p1"},
		{name: "exact mixed-case", input: "Team", want: "t1"},
		{name: "lowercase", input: "team", want: "t1"},
		{name: "uppercase", input: "TEAM", want: "t1"},
		{name: "lowercase with hash", input: "#team", want: "t1"},
		{name: "nested exact", input: "Team/SysAd", want: "c1"},
		{name: "nested lowercase", input: "team/sysad", want: "c1"},
		{name: "nested uppercase", input: "TEAM/SYSAD", want: "c1"},
		{name: "nested mixed-case with hash", input: "#TeAm/SySaD", want: "c1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			id, err := FindByPath(list, tc.input)
			require.NoError(t, err)
			assert.Equal(t, tc.want, id)
		})
	}
	t.Run("not found", func(t *testing.T) {
		t.Parallel()
		_, err := FindByPath(list, "does-not-exist")
		require.Error(t, err)
	})
}
