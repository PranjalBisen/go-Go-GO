package main
import "fmt"

func addByValue(n int) {
	n += 10
}

func addByPointer(n *int) {
	*n += 10
}

func main() {
	score := 50
	addByValue(score)
	fmt.Println("After addByValue:", score) // 50

	addByPointer(&score)
	fmt.Println("After addByPointer:", score) // 60
}