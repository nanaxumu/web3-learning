package main

import (
	"fmt"
)

/*
	给定一个由整数组成的非空数组所表示的非负整数，在该数的基础上加一
*/

func main() {
	//digits := []int{4, 3, 2, 1}
	digits := []int{4, 3, 9, 9}
	//digits := []int{9, 9, 9}
	ints := plusOne(digits)
	fmt.Println(ints)

}

func plusOne(digits []int) []int {
	n := len(digits)
	for i := n - 1; i >= 0; i-- {
		//找到从末尾开始第一个不为9的数, 将其加1
		if digits[i] != 9 {
			digits[i]++
			//i索引后的数字全部置为0
			for j := i + 1; j < n; j++ {
				digits[j] = 0
			}
			return digits
		}
	}
	//digits中所有位置的数字都为9
	digits = make([]int, n+1)
	digits[0] = 1
	return digits
}
