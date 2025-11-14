package main

import "fmt"

/*
	两数之和
	给定一个整数数组 nums 和一个整数目标值 target，请你在该数组中找出 和为目标值 target  的那 两个 整数，并返回它们的数组下标。
*/

func main() {
	nums := []int{2, 11, 7, 15}
	target := 9

	indexSlice := twoSum(nums, target)
	fmt.Println(indexSlice)

}

func twoSum(nums []int, target int) []int {
	for i := 0; i < len(nums); i++ {
		for j := i + 1; j < len(nums); j++ {
			if nums[i]+nums[j] == target {
				fmt.Printf("(%v,%v)\n", nums[i], nums[j])
				return []int{i, j}
			}
		}
	}
	return nil
}
