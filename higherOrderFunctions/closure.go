package main
import "fmt"

func main(){
	c1 := counter(100)
	c2 := counter(50)
	fmt.Println(c1(5))
	fmt.Println(c2(500))
}

func counter(start int) func(int) int{
	total := start
	return func(step int) int {
		total += step
		return total
	}
}