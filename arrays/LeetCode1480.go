// Given an array nums.
// We define a running sum of an array as runningSum[i] = sum(nums[0]…nums[i]).
// Return the running sum of nums.

package main
import "fmt"

func main(){
	nums := []int{1, 2, 3, 4}
	ans:=runningSum(nums)
	printSlice(ans)
	printSlice(nums)
}

func runningSum (nums []int)[] int{
	ans := nums
	for i:=1;i<len(nums);i++{
		ans[i]=ans[i-1]+nums[i]
	}
	return ans
}
func printSlice (s []int){
	// for i:=0;i<len(s);i++{
	// 	fmt.Printf("%v ",s[i])
	// }
	for i, val := range s {
		fmt.Println(i, val)
	}
}