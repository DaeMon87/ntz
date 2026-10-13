//go:build integration

package download

import (
	"testing"
)

func TestDownloadProcessor_withLegitimateInput_shouldSuccessfullyReturn(t *testing.T) {

	err := ExecuteYTDownload("https://www.youtube.com/watch?v=AuBXeF5acqE", "testfile")
	if err != nil {
		t.Errorf("Error occured during download [%s]", err)
	}
}
