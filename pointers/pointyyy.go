package main
import "fmt"

func main() {
	x := 42
	p := &x

	fmt.Printf("x value: %d | x address: %p\n", x, &x)
	fmt.Printf("p value (address of x): %p | p's own address: %p\n", p, &p)
	fmt.Printf("value at p (*p): %d\n", *p)

	*p = 100
	fmt.Printf("x after *p = 100: %d\n", x)
}