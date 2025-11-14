package main

import (
	"fmt"
)

/*
	查找字符串数组中的最长公共前缀

	编写一个函数来查找字符串数组中的最长公共前缀。
	如果不存在公共前缀，返回空字符串 ""。
*/

func main() {
	//strs := []string{"flower", "flow", "flight"}
	//strs := []string{"dog", "racecar", "car"}
	//strs := []string{"a"}
	strs := []string{"ab", "a"}
	prefixStr := longestCommonPrefix(strs)
	fmt.Println("最长公共前缀:", prefixStr)
}

func longestCommonPrefix(strs []string) string {
	if len(strs) == 0 {
		return ""
	}

	for i := 0; i < len(strs[0]); i++ {
		char := strs[0][i]
		//fmt.Println("char=", string(char))

		//检其他字符串在相同位置的字符是否相同
		for j := 1; j < len(strs); j++ {
			if i >= len(strs[j]) || strs[j][i] != char {
				return strs[0][:i]
			}
		}
	}
	//如果切片中只有一个字符串, 那么这个字符串本身就是公共前缀
	return strs[0]
}
