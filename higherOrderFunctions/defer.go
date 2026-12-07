package main
import "fmt"

func main(){
	// In simple terms, defer is your GUARANTEED executable statement,
	// which returns itself after the function is returned, usefull 
	// for closing an opened file or DB connection or Locks
	err := updateProfile("Pranjal", 22)
	if err != nil {
		fmt.Printf("Failed: %v\n", err)
	}
	err = updateProfile("Bisen", -5)
	if err != nil {
		fmt.Printf("Failed: %v\n", err)
	}
}

func updateProfile(name string, age int) error {
	fmt.Printf("1. Opening DB connection for %s...\n", name)
	// Guaranteed to run before updateProfile exits — even on an early error return
	defer fmt.Printf("3. Closing DB connection for %s.\n", name)
	if age < 0 {
		return fmt.Errorf("invalid age: %d", age)
	}
	fmt.Printf("2. Updated %s's age to %d\n", name, age)
	return nil
}
