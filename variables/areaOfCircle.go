package main
import "fmt"

func main(){
	const pi = 3.14
	var radius float64
	var area float64
	fmt.Printf("Enter the radius of Circle: ")
	fmt.Scan(&radius)
	area = pi*radius*radius
	fmt.Printf("Area of given circle is %.2f",area)
}