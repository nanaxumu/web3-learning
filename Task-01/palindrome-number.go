package main

import (
	"fmt"
	"strconv"
)

/*
给你一个整数 x ，如果 x 是一个回文整数，返回 true ；否则，返回 false 。

回文数是指正序（从左向右）和倒序（从右向左）读都是一样的整数。
*/
func main() {
	//num := 12321
	//num := 123456
	num := 0
	flag := isPalindrome(num)
	fmt.Printf("%d是回文数吗?: %t\n", num, flag)
}

// isPalindrome 判断一个整数是否为回文数
func isPalindrome(x int) bool {
	if x < 0 {
		return false
	}
	str := strconv.Itoa(x)
	reverseStr := reverse(str)
	fmt.Println("reverseStr=", reverseStr)

	return str == reverseStr
}

// reverse 反转字符串
func reverse(str string) string {
	runes := []rune(str)
	var science []rune
	for i := len(runes) - 1; i >= 0; i-- {
		science = append(science, runes[i])
	}
	return string(science)
}
