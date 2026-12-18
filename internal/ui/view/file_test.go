package view

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/akimon658/traq-cli/internal/domain/file"
)

func TestWriteFileSaved(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	err := WriteFileSaved(&buf, file.DownloadResult{
		FileID: testFileUUID1,
		Path:   "./report.pdf",
		Size:   12345,
	})
	assert.NoError(t, err)
	assert.Equal(
		t,
		"saved 12345 bytes to ./report.pdf (id:"+testFileID1+")\n",
		buf.String(),
	)
}
