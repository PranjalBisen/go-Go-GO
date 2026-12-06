package main
import "fmt"

func main(){
	var n int
	fmt.Println("Enter N value:")
	fmt.Scan(&n)
	for i:=0;i<n;i++ {
		fmt.Println("O/P: ",i)
	}
}