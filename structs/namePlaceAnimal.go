package main
import "fmt"

type namePlaceAnimal struct {
	name string
	place string
	animal string
	// name,place,animal string
	thing thingChaStruct
}

type thingChaStruct struct {
	thing string
	amount int
}
func main(){
	name := "Pranjal"
	place := "Gondia"
	animal := "Pookie Panda"
	thing := "Pav Bhaji"
	amount := 100
	combinedThingAmount:= thingChaStruct{thing,amount}
	printStruct(namePlaceAnimal{name,place,animal,combinedThingAmount})
	printName(namePlaceAnimal{name: name})
}

func printStruct(obj namePlaceAnimal){
	fmt.Printf("Name: %v, Place: %v, Animal: %v",obj.name,obj.place,obj.animal)
}
func printName(obj namePlaceAnimal){
	fmt.Printf("Name: %v",obj.name)
}