// internal/notify/notify_test.go
package notify

import (
	"bytes"
	"strings"
	"testing"
)

func TestLogNotifierWritesStage(t *testing.T) {
	var buf bytes.Buffer
	n := NewLogNotifier(&buf)
	if err := n.Notify(3, "1h remaining"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "stage=3") || !strings.Contains(buf.String(), "1h remaining") {
		t.Fatalf("log missing content: %q", buf.String())
	}
}
