package main

import (
	"fmt"
	"golang-algo/ch_patterns"
)

//func main() {
//	ch1 := make(chan int)/
//	ch2 := make(chan int)
//
//	go func() {
//		defer close(ch1)
//		ch1 <- 1
//		ch1 <- 2
//		ch1 <- 3
//	}()
//
//	go func() {
//		defer close(ch2)
//		ch1 <- 3
//		ch1 <- 4
//		ch1 <- 5
//	}()
//
//	ch := ch_patterns.MergeChannels[int](ch1, ch2)
//
//	for v := range ch {
//		fmt.Println(v)
//	}
//
//}

func main() {
	ch := make(chan int)

	go func() {
		ch <- 1
		ch <- 2
		ch <- 3
		ch <- 4
		ch <- 5
		ch <- 6
		close(ch)
	}()

	channels := ch_patterns.SplitChannels[int](ch, 2)

	for i, channel := range channels {
		for v := range channel {
			fmt.Printf("ch%d %d\n", i, v)
		}

	}
}
