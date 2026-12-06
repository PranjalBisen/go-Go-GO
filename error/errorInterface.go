package main
import (
	"fmt"
	"strconv"
)

// type error interface {
// 	error() string
// }
type divideError struct {
	dividend float64
}

func (de divideError) Error() string {
	return fmt.Sprintf("cannot divide %v by zero", de.dividend)
}

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, divideError{dividend: a}
	}
	return a / b, nil
}

func main(){
	integer, err := strconv.Atoi("11")
	if err !=nil{
		fmt.Println("ERRRORRRR: ",err)
	} else{
		fmt.Println("Check out our number: ",integer)
	}
	ans, err := divide(10, 0)
	if err != nil {
		fmt.Println("DIVIDE ERROR:", err)
	} else {
		fmt.Println("Answer:", ans)
	}
}