package ch_patterns

import (
	"context"
	"sync"
)

func WPool[T any, R any](
	ctx context.Context,
	n int,
	in chan T,
	out chan R,
	fn func(T) R,
) {
	wg := &sync.WaitGroup{}

	worker := func() {
		defer wg.Done()
		for {
			select {
			case <-ctx.Done():
				return
			case v, ok := <-in:
				if !ok {
					return
				}
				r := fn(v)

				select {
				case <-ctx.Done():
					return
				default:
					out <- r
				}
			}
		}
	}

	for i := 0; i < n; i++ {
		wg.Add(1)
		worker()
	}

	wg.Wait()
	close(out)
}
