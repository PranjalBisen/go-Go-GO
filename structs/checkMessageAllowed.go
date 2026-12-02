package main
import "fmt"

func main(){
	pranjal := user{name: "Pranjal", number: 10}
	bisen := user{name: "Bisen", number: 11}
	info := messageToSend{message:"HEHEHE",sender:pranjal,receiver:bisen}

	if(checkMessageAllowed(info)){
		fmt.Printf("YESSSSSS")
	} else {
		fmt.Printf("NOOOO")
	}
}

type messageToSend struct{
	message string
	sender user
	receiver user
}

type user struct {
	name string
	number int
}

func checkMessageAllowed(obj messageToSend) bool{
	if obj.sender.name!="" && obj.receiver.name!="" && obj.sender.number>0 && obj.receiver.number>0{
		return true
	} else {
		return false
	}
}