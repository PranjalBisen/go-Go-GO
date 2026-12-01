package main
import "fmt"

func main(){
	var x,y int
	fmt.Printf("Enter two numbers and check their sum\n")
	fmt.Scan(&x,&y)
	fmt.Printf("Sum is %v",complexAdd(add(x,y),10))
}

func add (x, y int) int {
	return x+y
}

func complexAdd (xy, z int) int{
	return xy+z;
}