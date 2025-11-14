package main

import (
	"fmt"
	"sync"
	"time"
)

/*
题目 ：设计一个任务调度器，接收一组任务（可以用函数表示），并使用协程并发执行这些任务，同时统计每个任务的执行时间。
考察点 ：协程原理、并发任务调度。
*/

// Task 任务结构体
type Task struct {
	ID   int
	Name string
	Run  func() error
}

// TaskResult 任务执行结果
type TaskResult struct {
	TaskID   int
	TasKName string
	Duration time.Duration
	Err      error
}

// NewTask 创建新任务
func NewTask(id int, name string, fn func() error) *Task {
	return &Task{
		ID:   id,
		Name: name,
		Run:  fn,
	}
}

// Execute 执行任务
func (t *Task) Execute() error {
	fmt.Printf("开始执行任务: %s\n", t.Name)
	return t.Run()
}

// TaskScheduler TaskSchedule 任务调度器
type TaskScheduler struct {
	tasks []*Task
}

// NewTaskScheduler 创建新的任务调度器
func NewTaskScheduler() *TaskScheduler {
	return &TaskScheduler{
		tasks: make([]*Task, 0),
	}
}

// AddTask 添加任务
func (ts *TaskScheduler) AddTask(task *Task) {
	ts.tasks = append(ts.tasks, task)
}

// Schedule 并发执行所有任务并返回结果
func (ts *TaskScheduler) Schedule() []TaskResult {
	var wg sync.WaitGroup
	var mu sync.Mutex
	results := make([]TaskResult, 0, len(ts.tasks))

	for _, task := range ts.tasks {
		wg.Add(1)
		go func(t *Task) {
			defer wg.Done()

			startTime := time.Now()
			result := TaskResult{TaskID: t.ID, TasKName: t.Name}

			//执行任务并捕获错误
			if err := t.Execute(); err != nil {
				result.Err = err
			}
			//捕获任务执行中的panic(避免单个任务崩溃影响整体)
			defer func() {
				result.Duration = time.Since(startTime)
				//并发安全添加结果
				mu.Lock()
				results = append(results, result)
				mu.Unlock()
			}()
		}(task)
	}
	wg.Wait()
	return results
}

func main() {
	scheduler := NewTaskScheduler()

	//创建测试任务
	task1 := NewTask(1, "任务1", func() error {
		fmt.Println("任务1开始执行...")
		time.Sleep(2 * time.Second)
		fmt.Println("任务1执行完成")
		return nil
	})

	task2 := NewTask(2, "任务2", func() error {
		fmt.Println("任务2开始执行...")
		sum := 0
		for i := 0; i < 1000000000; i++ {
			sum += i
		}
		fmt.Printf("任务2计算结果: %d\n", sum)
		fmt.Println("任务2执行完成")
		return nil
	})

	task3 := NewTask(3, "任务3", func() (err error) {
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("任务执行异常: %v", r)
			}
		}()
		fmt.Println("任务3开始执行...")
		a, b := 8, 0
		num := a / b
		fmt.Printf("任务3-计算任务结果：%d\n", num)
		fmt.Println("任务3执行完成")
		return nil
	})

	//添加任务到调度器
	scheduler.AddTask(task1)
	scheduler.AddTask(task2)
	scheduler.AddTask(task3)

	//执行所有任务
	fmt.Println("========= 任务调度器启动 =========")

	totalStart := time.Now()
	results := scheduler.Schedule()

	//输出结果
	fmt.Println("========= 所有任务执行完毕 =========")
	fmt.Printf("总耗时: %v\n\n", time.Since(totalStart))
	fmt.Println("任务执行详情:")

	for _, result := range results {
		if result.Err != nil {
			fmt.Printf("任务ID: %d, 任务名: %s, 耗时: %v, 错误: %v\n", result.TaskID, result.TasKName, result.Duration, result.Err)
		} else {
			fmt.Printf("任务ID: %d, 任务名: %s, 耗时: %v\n", result.TaskID, result.TasKName, result.Duration)
		}

	}
}
