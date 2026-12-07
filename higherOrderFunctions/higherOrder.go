package main
import "fmt"

func main(){
	names := listOfNames("Bisen")
	ans := formatAllSignatures(names,signature)
	fmt.Println(ans)
	greeter := curriedFormatter("Hello,")
	fmt.Println(formatAllSignatures(names, greeter))
}

func listOfNames(s string) []string{
	return []string{"Pranjal","Pranjuuu",s}
}

func signature(name string) string{
	return fmt.Sprintf("Signed By: %v",name)
}

func formatAllSignatures(messages []string, formatter func(string) string) []string {
	/*
	Higher-order function accepting a formatter function, which we later pass 
	into whatever we want that func to do, signature in this case
	*/
	formatted := make([]string, len(messages))
	for i, msg := range messages {
		formatted[i] = formatter(msg)
	}
	return formatted
}

func curriedFormatter(prefix string) func(string) string {
	// Curried function: takes a prefix and returns a custom formatter function
	return func(s string) string {
		return fmt.Sprintf("%s %v", prefix, s)
	}
}