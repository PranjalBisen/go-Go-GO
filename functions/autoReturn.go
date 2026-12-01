package main
import "fmt"

func main(){
	x,y,s := solve()
	fmt.Printf("%v %v --> %v",x,y,s)
}

func solve ()(x,y int, s string){
	x=10
	y=20
	s="Hehehhe"
	return
}