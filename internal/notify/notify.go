// internal/notify/notify.go
package notify

import (
	"fmt"
	"io"
	"time"
)

type Notifier interface {
	Notify(stage int, message string) error
}

type logNotifier struct{ w io.Writer }

func NewLogNotifier(w io.Writer) Notifier { return &logNotifier{w: w} }

func (l *logNotifier) Notify(stage int, message string) error {
	_, err := fmt.Fprintf(l.w, "%s deadman notify stage=%d %s\n",
		time.Now().UTC().Format(time.RFC3339), stage, message)
	return err
}
