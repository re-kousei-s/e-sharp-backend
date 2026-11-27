package health

import (
	"context"
	"time"
)

type Checker interface {
	Name() string
	Check(ctx context.Context) error
}

const defaultTimeout = 2 * time.Second

type Target struct {
	Checker Checker
	Timeout time.Duration
}

func (t Target) timeout() time.Duration {
	if t.Timeout <= 0 {
		return defaultTimeout
	}
	return t.Timeout
}
