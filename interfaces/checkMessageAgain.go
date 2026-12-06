package main
import "fmt"

type smsMessage struct {
	phoneNumber int
}
type emailMessage struct{
	email string
}

func (s smsMessage) sendMessage() bool{
	if s.phoneNumber!=0{
		return true
	} else {
		return false
	}
}

func (s emailMessage) sendMessage() bool{
	if s.email!=""{
		return true
	} else {
		return false
	}
}

type message interface {
	sendMessage() bool
}

func attemptMessage (m message){
	if m.sendMessage() {
		fmt.Println("Yes, I can send this message!")
	} else {
		fmt.Println("No, I cannot send this message.")
	}
}
func main(){
	mySmsMessage := smsMessage{
		phoneNumber : 100,
	}
	myEmailMessage := emailMessage{
		email : "pranjaldbisen@gmail.com",
	}
	// if mySmsMessage.sendMessage() {
	// 	fmt.Println("Yes I can send sms message")
	// } else{
	// 	fmt.Println("Yes I cannot send sms message")
	// }
	// if myEmailMessage.sendMessage() {
	// 	fmt.Println("Yes I can send email message")
	// } else{
	// 	fmt.Println("Yes I cannot send email message")
	// }
	attemptMessage(mySmsMessage)
	attemptMessage(myEmailMessage)
}
