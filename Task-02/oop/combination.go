package main

import "fmt"

/*
	题目 ：使用组合的方式创建一个 Person 结构体，包含 Name 和 Age 字段，
	再创建一个 Employee 结构体，组合 Person 结构体并添加 EmployeeID 字段。
	为 Employee 结构体实现一个 PrintInfo() 方法，输出员工的信息。
*/

type Person struct {
	Name string
	Age  int
}

type Employee struct {
	Person     Person
	EmployeeID int
}

func (e Employee) PrintInfo() {
	fmt.Printf("Name=%v, Age=%v,EmployeeID=%v\n", e.Person.Name, e.Person.Age, e.EmployeeID)
}

func main() {
	e := Employee{Person{"张三", 18}, 1001}
	e.PrintInfo()
}
