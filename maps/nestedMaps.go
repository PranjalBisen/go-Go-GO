package main
import "fmt"

func main (){
	mp := make(map[string]map[string]int)
	addCount(mp,"Pranjal","Bisen")
	addCount(mp,"Pranjal","Bisen")
	addCount(mp,"Pranjal","Bisen")
	addCount(mp,"Pranjal","Loosserrrr")
	fmt.Printf("%v %v --> %v\n","Pranjal","Bisen",mp["Pranjal"]["Bisen"])
	printMap(mp)
}

func addCount(mp map[string]map[string]int, firstName, lastName string) {
	if mp[firstName] == nil {
		mp[firstName] = make(map[string]int)
	}
	// pahile fakt firstnmae wala runtime war banel
	// so panic nahi aala pahije mhanun aapan lastname 
	// wala map swatah initialize kru 
	// IMP: It happens once for each unique firstName
	mp[firstName][lastName]++
}

func printMap(mp map[string]map[string]int){
	for firstName, lastNameMap := range mp {
		for lastName, count := range lastNameMap {
			fmt.Printf("%v %v --> %v\n", firstName, lastName, count)
		}
	}
}