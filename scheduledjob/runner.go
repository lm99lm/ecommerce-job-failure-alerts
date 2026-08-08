package scheduledjob

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

type ErrorCapture interface {
	CaptureError(context.Context, string, string) error
}

type Runner struct {
	capture ErrorCapture
}

func NewRunner(capture ErrorCapture) *Runner {
	return &Runner{capture: capture}
}

func (r *Runner) Run(ctx context.Context, jobName string, job func(context.Context) error) error {
	if err := job(ctx); err != nil {
		exception := fmt.Sprintf("scheduled ecommerce job %q: %v", jobName, err)
		captureErr := r.capture.CaptureError(ctx, exception, newRunKey())
		if captureErr != nil {
			return fmt.Errorf("%w; capture error: %v", err, captureErr)
		}
		return err
	}
	return nil
}

func newRunKey() string {
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		panic(fmt.Sprintf("create run id: %v", err))
	}
	return "ecommerce-job-" + hex.EncodeToString(id[:])
}
