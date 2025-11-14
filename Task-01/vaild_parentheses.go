package main

import "fmt"

/*
	给定一个只包括 '('，')'，'{'，'}'，'['，']' 的字符串，判断字符串是否有效
*/

func main() {
	//s := "()"
	//s := "()[]{}"
	//s := "(]"
	//s := "[])"
	//s := "([])"
	s := "([)]"

	flag := isValid(s)
	fmt.Println("字符串是否有效:", flag)

}

func isValid(s string) bool {
	//字符串长度必须为偶数, 括号才能配对
	if len(s)%2 != 0 {
		return false
	}
	//定义右括号和左括号的映射
	pairs := map[byte]byte{
		')': '(',
		'}': '{',
		']': '[',
	}
	//使用栈来存储左括号
	var stack []byte
	for i := 0; i < len(s); i++ {
		//如果是左括号, 入栈
		if s[i] == '(' || s[i] == '[' || s[i] == '{' {
			stack = append(stack, s[i])
		} else {
			//如果是右括号, 栈为空, 说明没有匹配到左括号
			if len(stack) == 0 {
				return false
			}
			//检查栈顶元素是否匹配
			if stack[len(stack)-1] != pairs[s[i]] {
				return false
			}
			//匹配成功, 出栈
			stack = stack[:len(stack)-1]
		}
	}
	return len(stack) == 0
}
