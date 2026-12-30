// Guard keeps one failing background job from taking the whole server down. An unrecovered panic in any goroutine ends
// the Go process, so every goroutine the server starts on its own goes through Do, Go or Every: the panic is logged
// with its stack and the job carries on with its next round. Guarded code must release its locks with defer, or the
// round after a panic would wait for them forever.
package guard

import (
	"context"
	"runtime/debug"
	"time"

	"go.uber.org/zap"
)

func Do(logger *zap.Logger, name string, fn func()) (ok bool) {
	defer func() {
		cause := recover()
		if cause == nil {
			return
		}
		ok = false
		if logger != nil {
			logger.Error("background job panicked, server keeps running",
				zap.String("job", name),
				zap.Any("panic", cause),
				zap.ByteString("stack", debug.Stack()))
		}
	}()
	fn()
	return true
}

func Go(logger *zap.Logger, name string, fn func()) {
	go Do(logger, name, fn)
}

func Every(ctx context.Context, logger *zap.Logger, name string, interval time.Duration, fn func()) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			Do(logger, name, fn)
		}
	}
}
