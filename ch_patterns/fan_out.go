package ch_patterns

import "sync"

//func SplitChannels[T any](input chan T, chunks int) []chan T {
//	out := make([]chan T, chunks)
//	wg := &sync.WaitGroup{}
//
//	for i := range out {
//		out[i] = make(chan T)
//	}
//
//	idx := 0
//	wg.Add(1)
//	go func() {
//		defer wg.Done()
//		for v := range input {
//			out[idx%chunks] <- v
//			idx++
//		}
//	}()
//
//	go func() {
//		wg.Wait()
//		for _, ch := range out {
//			close(ch)
//		}
//	}()
//
//	return out
//}

func SplitChannels[T any](input chan T, chunks int) []chan T {
	out := make([]chan T, 0, chunks)

	for i := range out {
		out[i] = make(chan T)
	}

	wg := sync.WaitGroup{}
	idx := 0

	wg.Add(1)
	go func() {
		defer wg.Done()
		for v := range input {
			chNumber := idx % chunks
			out[chNumber] <- v
			idx++
		}
	}()

	go func() {
		wg.Wait()
		for _, ch := range out {
			close(ch)
		}
	}()

	return out
}
