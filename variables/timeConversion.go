package main
import "fmt"

func main(){
	hours := 4
	fmt.Printf("Let us convert %v hours in seconds\n",hours)
	fmt.Printf("We will simply do hours*60*60\n")
	hoursInSecond := hours*60*60
	fmt.Println("Hours In Second =",hoursInSecond)

}