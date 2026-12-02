package main
import "fmt"

func main(){
	me := struct{
		name string
		age int
	}{
		name: "Pranjal",
		age: 22,
	}
	printStruct(me)
	// Very beautiful point here, since its an anonymous struct
	// i cant directly write func printStruct(obj me), because me is assigned as 
	// a struct but we have to provide a schema/definition of that struct beforehand
}

func printStruct(obj struct{
	name string
	age int
	}){
	fmt.Printf("Name: %v, Age: %v",obj.name,obj.age)
}