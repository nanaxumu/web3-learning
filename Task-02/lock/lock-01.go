package main

import (
	"fmt"
	"sync"
)

/*
题目 ：编写一个程序，使用 sync.Mutex 来保护一个共享的计数器。启动10个协程，每个协程对计数器进行1000次递增操作，最后输出计数器的值。
考察点 ： sync.Mutex 的使用、并发数据安全。
*/

type Counter struct {
	mu    sync.Mutex
	count int
}

// 计数器加一
func (c *Counter) add() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.count++
}

// 获取计数器结果
func (c *Counter) get() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.count
}

func main() {
	wg := sync.WaitGroup{}
	c := Counter{}

	const num = 10
	const numIncrement = 1000
	for i := 1; i <= num; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			for j := 1; j <= numIncrement; j++ {
				c.add()
			}
		}(i)
	}

	wg.Wait()
	fmt.Println("计数器最终值为:", c.get())
}
