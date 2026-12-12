package main

import (
	"fmt"
	"time"
)

func main() {
	judge(35)
	judge(44)
}

func fibo(n int) int {
	if n <= 1 {
		return n
	}
	return fibo(n-1) + fibo(n-2)
}

func judge(n int) {
	done := make(chan int, 1)
	go func() {
		done <- fibo(n)
	}()
	timeout := time.After(1 * time.Second)
	fmt.Printf("fibo(%d) ", n)
	for {
		select {
		case ans := <-done:
			fmt.Printf(" AC: %d\n", ans)
			return
		case <-timeout:
			fmt.Printf(" TLE!\n")
			return
		default:
			fmt.Print(".")
			time.Sleep(150 * time.Millisecond)
		}
	}
}