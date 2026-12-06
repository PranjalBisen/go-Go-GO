package main
import "fmt"

func main(){
	var myName [2] string
	// var myNameDynamic [] string 
	fmt.Println("Enter your first and last name")
	fmt.Scan(&myName[0],&myName[1])
	for i:=0;i<len(myName);i++{
		fmt.Printf("Arr %v = %v\n",i,myName[i])
	}
	count := make([]int,10)
	printSlice(count)
	count =append(count,11,12)
	printSlice(count)
}

func printSlice (s []int){
	// for i:=0;i<len(s);i++{
	// 	fmt.Printf("%v ",s[i])
	// }
	for i, val := range s {
		fmt.Println(i, val)
	}
}