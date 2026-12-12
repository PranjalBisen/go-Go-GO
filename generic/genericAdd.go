package main
import "fmt"

type num interface {
	~int | ~float64
}

func main() {
	fmt.Println(add(3, 5))
	fmt.Println(add(1.5, 2.5))
}

func add[T num](num1, num2 T) T {
	return num1 + num2
}