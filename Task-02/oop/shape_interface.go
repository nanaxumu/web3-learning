package main

import (
	"fmt"
	"math"
)

/*
题目 ：定义一个 Shape 接口，包含 Area() 和 Perimeter() 两个方法。
然后创建 Rectangle 和 Circle 结构体，实现 Shape 接口。
在主函数中，创建这两个结构体的实例，并调用它们的 Area() 和 Perimeter() 方法。
考察点 ：接口的定义与实现、面向对象编程风格。
*/
func main() {
	r := Rectangle{length: 7.2, width: 8.3}
	area := r.Area()
	perimeter := r.Perimeter()
	fmt.Printf("Rectangle的面积=%.2f, 周长=%.2f\n", area, perimeter)

	circle := Circle{radius: 2.5}
	fmt.Printf("Circle的面积=%.2f, 周长=%.2f\n", circle.Area(), circle.Perimeter())

}

type Shape interface {
	// Area 面积
	Area() float64
	// Perimeter 周长
	Perimeter() float64
}

// Rectangle 矩形
type Rectangle struct {
	length float64
	width  float64
}

func (r Rectangle) Area() float64 {
	return r.length * r.width
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.length + r.width)
}

// Circle 圆形
type Circle struct {
	radius float64
}

func (c Circle) Area() float64 {
	return 2 * math.Pi * c.radius
}

func (c Circle) Perimeter() float64 {
	return math.Pi * math.Pow(c.radius, 2)
}
