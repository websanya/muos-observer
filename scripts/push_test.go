package scripts

import (
	"os/exec"
	"testing"
)

func TestReadStateFallback(t *testing.T) {
	output, err := exec.Command("sh", "test-read-state.sh").CombinedOutput()
	if err != nil {
		t.Fatalf("state lookup: %v\n%s", err, output)
	}
}
