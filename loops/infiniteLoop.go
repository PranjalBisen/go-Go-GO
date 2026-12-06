package main
import "fmt"

func main(){
	x:=1
	for{
		if x==64{
			break
		}else{
			fmt.Println("O/P: ",x)
			x<<=1
		}
	}
}