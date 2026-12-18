package cli

import (
	"path/filepath"
	"testing"
	"uuid"

	"github.com/stretchr/testify/assert"
	gotraq "github.com/traPtitech/go-traq"
	"go.uber.org/mock/gomock"

	"github.com/akimon658/traq-cli/internal/domain/traq"
	"github.com/akimon658/traq-cli/internal/foundation/exit"
)

func TestFileDownload(t *testing.T) {
	t.Parallel()

	const fileIDStr = "33333333-3333-3333-3333-333333333333"
	fileID := uuid.MustParse(fileIDStr)

	t.Run("ok", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().GetFileMeta(gomock.Any(), fileID).
			Return(&gotraq.FileInfo{Id: fileIDStr, Name: "report.pdf", Size: 5}, nil)
		mc.EXPECT().GetFile(gomock.Any(), fileID).Return(writeTempDownload(t, "hello"), nil)

		dst := filepath.Join(t.TempDir(), "downloaded.txt")
		_, err := runCLIWithResolver(
			t, unitEnv(), stubResolve(mc, nil), "file", "download", fileIDStr, "--out", dst,
		)
		assert.NoError(t, err)
	})

	t.Run("missing parent", func(t *testing.T) {
		t.Parallel()
		mc := traq.NewMockClient(gomock.NewController(t))
		mc.EXPECT().GetFileMeta(gomock.Any(), fileID).
			Return(&gotraq.FileInfo{Id: fileIDStr, Name: "report.pdf", Size: 1}, nil)

		dst := filepath.Join(t.TempDir(), "missing", "out.txt")
		_, err := runCLIWithResolver(
			t, unitEnv(), stubResolve(mc, nil), "file", "download", fileIDStr, "--out", dst,
		)
		var ec *exit.Error
		if assert.ErrorAs(t, err, &ec) {
			assert.Equal(t, exit.General, ec.Code)
		}
		assert.ErrorContains(t, err, "no such directory")
	})
}
