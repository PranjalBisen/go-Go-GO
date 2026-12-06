package main
import "fmt"

func main(){
	x := 1
	for x<100{
		fmt.Println("Value: ",x)
		x<<=1
	}
}