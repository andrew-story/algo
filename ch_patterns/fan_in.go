package ch_patterns

import "sync"

//func MergeChannels[T any](channels ...chan T) chan T {
//	out := make(chan T)
//	wg := &sync.WaitGroup{}
//
//	for _, ch := range channels {
//		wg.Add(1)
//		go func() {
//			defer wg.Done()
//			for v := range ch {
//				out <- v
//			}
//		}()
//	}
//
//	go func() {
//		wg.Wait()
//		close(out)
//	}()
//
//	return out
//}

func MergeChannels[T any](channels ...chan T) chan T {
	out := make(chan T)
	wg := sync.WaitGroup{}

	for _, channel := range channels {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for v := range channel {
				out <- v
			}
		}()
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}
