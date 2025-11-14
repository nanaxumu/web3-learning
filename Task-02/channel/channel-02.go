package main

import (
	"fmt"
	"sync"
)

/*
	题目 ：实现一个带有缓冲的通道，生产者协程向通道中发送100个整数，消费者协程从通道中接收这些整数并打印。
	考察点 ：通道的缓冲机制。

*/

func main() {
	var wg sync.WaitGroup
	//创建一个带缓冲的通道,缓冲区大小为10
	intChan := make(chan int, 10)

	wg.Add(2)
	go producer(intChan, &wg)
	go consumer(intChan, &wg)

	wg.Wait()
	fmt.Println("main end")
}

func consumer(intChan chan int, wg *sync.WaitGroup) {
	defer wg.Done()
	for v := range intChan {
		fmt.Println("收到数据:", v)
	}
}

func producer(intChan chan int, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 0; i < 100; i++ {
		intChan <- i
	}
	close(intChan)
}
