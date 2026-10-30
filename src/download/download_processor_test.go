//go:build integration

package download

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDownloadProcessor_withLegitimateInput_shouldSuccessfullyReturn(t *testing.T) {
	output := filepath.Join(t.TempDir(), "testfile")
	err := ExecuteYTDownload("https://www.youtube.com/watch?v=AuBXeF5acqE", output)
	if err != nil {
		t.Fatalf("Error occurred during download [%s]", err)
	}
	info, err := os.Stat(output)
	if err != nil {
		t.Fatalf("expected output file at %s: %v", output, err)
	}
	if info.Size() == 0 {
		t.Errorf("expected non-empty download, got 0 bytes")
	}
}
