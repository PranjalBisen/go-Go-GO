package main
import "fmt"
import "math/rand/v2"

func main(){
	var number int
	// lucky := rand.IntN(1)
	fmt.Printf("Try your luck here: ")
	fmt.Scan(&number)
	// if lucky == number {
	if lucky := rand.IntN(100); lucky == number{
		// initializing the variable inside if block will scope it to this if else only
		fmt.Printf("Luckkkyyyy")
	} else if lucky > 5 {
		fmt.Printf("Lill luckkyyy")
	} else {
		fmt.Printf("Loosserrrr")
	}
}