package main

import (
	"fmt"
	"time"
)

func main() {
	n := 2_000_000

	start1 := time.Now()
	seqCount := countPrimes(1, n)
	fmt.Printf("Sequential: %d primes in %v\n", seqCount, time.Since(start1))

	start2 := time.Now()
	ch := make(chan int)

	go func() { ch <- countPrimes(1, n/2) }()
	go func() { ch <- countPrimes(n/2+1, n) }()

	parCount := <-ch + <-ch
	fmt.Printf("2 Goroutines: %d primes in %v\n", parCount, time.Since(start2))
}

func countPrimes(start, end int) int {
	count := 0
	for i := start; i <= end; i++ {
		if isPrime(i) {
			count++
		}
	}
	return count
}

func isPrime(n int) bool {
	if n < 2 {
		return false
	}
	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			return false
		}
	}
	return true
}