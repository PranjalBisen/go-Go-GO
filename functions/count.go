package main
import "fmt"

func main(){
	x := 10
	fmt.Printf("Before %v ",x)
	increment(&x)
	fmt.Printf("After %v ",x)
}

func increment(c *int){
	*c++
}