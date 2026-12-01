package main
import "fmt"

func main(){
	sum,response := solve(10,20,"Hehehehe")
	fmt.Printf("%v -> %v",sum,response)
}

func solve(x,y int, s string) (int, string){
	return x+y,s
}