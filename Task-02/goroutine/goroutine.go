package main

import (
	"fmt"
	"sync"
)

/*
题目 ：编写一个程序，使用 go 关键字启动两个协程，一个协程打印从1到10的奇数，另一个协程打印从2到10的偶数。
考察点 ： go 关键字的使用、协程的并发执行。
*/

var wg sync.WaitGroup

func main() {
	const numCurrency = 2
	const numIncrement = 10
	//打印奇数函数
	oddFunc := func() {
		for i := 1; i <= numIncrement; i++ {
			if i%2 == 1 {
				fmt.Println("奇数-", i)
			}
		}
	}

	//打印偶数函数
	evenFunc := func() {
		for i := 1; i <= numIncrement; i++ {
			if i%2 == 0 {
				fmt.Println("偶数-", i)
			}
		}
	}
	//-----------------------------------------------------------------------------

	wg.Add(numCurrency)
	go func() {
		defer wg.Done()
		oddFunc()
	}()

	go func() {
		defer wg.Done()
		evenFunc()
	}()

	wg.Wait()
	fmt.Println("main end")
}
