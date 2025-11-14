package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

/*
	题目 ：使用原子操作（ sync/atomic 包）实现一个无锁的计数器。启动10个协程，
	每个协程对计数器进行1000次递增操作，最后输出计数器的值。
	考察点 ：原子操作、并发数据安全。
*/

type AtomicCounter struct {
	counter int64
}

// 计数器加一
func (a *AtomicCounter) add() {
	atomic.AddInt64(&a.counter, 1)
}

// 获取计数器结果
func (a *AtomicCounter) get() int64 {
	return atomic.LoadInt64(&a.counter)
}

func main() {
	//定义一个全局的原子计数器, 初始值为0
	a := AtomicCounter{}

	wg := sync.WaitGroup{}

	const numCurrency = 10
	const numIncrement = 1000

	wg.Add(numCurrency)
	for i := 0; i < numCurrency; i++ {
		go func(n int) {
			defer wg.Done()
			for j := 0; j < numIncrement; j++ {
				//对计数器进行原子加1操作
				a.add()
			}
		}(i)
	}

	wg.Wait()
	fmt.Println("计数器最终值为:", a.get())
}
