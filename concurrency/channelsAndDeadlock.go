package main
import "fmt"

func main(){
	ch := make(chan int, 3)
	go func(){
		for i:=1;i<3;i++{
			ch<-i
		}
		close(ch)
	}()
	for i := range ch{
		fmt.Printf("Reading from channel %v",i)
	}
	// for i:=1;i<3;i++{
	// 	fmt.Printf("Reading from channel %v",<-ch)
	// }
}