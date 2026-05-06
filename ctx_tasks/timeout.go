package ctx_tasks

import (
	"context"
	"time"
)

func TaskWithTimeout(ctx context.Context, timeToSleep int) (struct{}, error) {
	ch := make(chan struct{})

	go func() {
		time.Sleep(time.Second * time.Duration(timeToSleep))
		ch <- struct{}{}
	}()

	select {
	case v := <-ch:
		return v, nil
	case <-ctx.Done():
		return struct{}{}, ctx.Err()
	}
}
