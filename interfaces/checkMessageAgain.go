package main
import "fmt"

type smsMessage struct {
	phoneNumber int
}
type emailMessage struct{
	email string
}
type pushNotifs struct{
	deviceToken string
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

func (s pushNotifs) sendMessage() bool{
	if s.deviceToken!=""{
		return true
	} else {
		return false
	}
}

type message interface {
	sendMessage() bool
}

func attemptMessage (m message){
	// if m.sendMessage() {
	// 	fmt.Println("Yes, I can send this message!")
	// } else {
	// 	fmt.Println("No, I cannot send this message.")
	// }
	switch v:= m.(type){
	case smsMessage :
		fmt.Printf("SMS printeddd %v\n",v.phoneNumber)
	case emailMessage:
		fmt.Printf("Email printeddd %v\n",v.email)
	case pushNotifs:
		fmt.Printf("Notiff printeddd %v\n",v.deviceToken)
	default:
		fmt.Println("Whats this my brothaaa")
	}
}

func inspect(x any) {
	switch v := x.(type) {
	case int:
		fmt.Println("It's an integer:", v)
	case string:
		fmt.Println("It's a string:", v)
	case smsMessage:
		fmt.Println("It's an SMS struct with number:", v.phoneNumber)
	default:
		fmt.Printf("Something else: %v\n", v)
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
	inspect(11)
	inspect("HEHEHE")
	// inspect()
	inspect(myEmailMessage)
}
