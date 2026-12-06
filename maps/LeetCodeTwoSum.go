// You are given an array of integers nums and an integer target,
// return indices of the two numbers such that they add up to target.
// You may assume that each input would have exactly one solution,
// and you may not use the same element twice.

// You can return the answer in any order.

package main
import "fmt"

func main(){
	nums := []int{2, 7, 11, 15}
	target := 9
	ans := twoSum(nums,target)
	fmt.Printf("idices are %v, %v",ans[0],ans[1])
}

func twoSum(nums []int, target int) []int {
	mp := make(map[int]int)
	for i,val := range nums {
		mp[val]=i
	}
	for i,val := range nums{
		k := target - val
		// idx, ok := mp[k]
		// if ok && idx!=i{
		// 	return []int {i,idx}
		// }
		if idx,ok := mp[k]; ok && idx!=i {
			return []int {i,idx}
		}
	}
	return nil
}