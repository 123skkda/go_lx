package main

import (
	"fmt"
	"math"
)

// Shape 接口定义了所有形状必须实现的方法
type Shape interface {
	Area() float64      // 计算面积
	Perimeter() float64 // 计算周长
}

// Rectangle 矩形结构体
type Rectangle struct {
	Width  float64
	Height float64
}

// Area 实现Rectangle的面积计算
func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

// Perimeter 实现Rectangle的周长计算
func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

// String 为Rectangle实现字符串表示（可选，便于打印）
func (r Rectangle) String() string {
	return fmt.Sprintf("矩形(宽:%.2f, 高:%.2f)", r.Width, r.Height)
}

// Circle 圆形结构体
type Circle struct {
	Radius float64
}

// Area 实现Circle的面积计算
func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

// Perimeter 实现Circle的周长计算
func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

// String 为Circle实现字符串表示（可选，便于打印）
func (c Circle) String() string {
	return fmt.Sprintf("圆形(半径:%.2f)", c.Radius)
}

// Triangle 三角形结构体（额外添加的形状）
type Triangle struct {
	A, B, C float64 // 三边长
}

// Area 实现Triangle的面积计算（使用海伦公式）
func (t Triangle) Area() float64 {
	s := (t.A + t.B + t.C) / 2 // 半周长
	return math.Sqrt(s * (s - t.A) * (s - t.B) * (s - t.C))
}

// Perimeter 实现Triangle的周长计算
func (t Triangle) Perimeter() float64 {
	return t.A + t.B + t.C
}

// String 为Triangle实现字符串表示
func (t Triangle) String() string {
	return fmt.Sprintf("三角形(边长:%.2f, %.2f, %.2f)", t.A, t.B, t.C)
}

// printShapeInfo 打印形状信息的通用函数
func printShapeInfo(s Shape) {
	fmt.Printf("%v:\n", s)
	fmt.Printf("  面积: %.2f\n", s.Area())
	fmt.Printf("  周长: %.2f\n", s.Perimeter())
	fmt.Println()
}

// calculateTotalArea 计算多个形状的总面积
func calculateTotalArea(shapes []Shape) float64 {
	total := 0.0
	for _, shape := range shapes {
		total += shape.Area()
	}
	return total
}

// calculateTotalPerimeter 计算多个形状的总周长
func calculateTotalPerimeter(shapes []Shape) float64 {
	total := 0.0
	for _, shape := range shapes {
		total += shape.Perimeter()
	}
	return total
}

func main() {
	fmt.Println("=== Shape接口演示程序 ===\n")
	
	// 创建不同形状的实例
	rect1 := Rectangle{Width: 5.0, Height: 3.0}
	rect2 := Rectangle{Width: 4.0, Height: 6.0}
	circle1 := Circle{Radius: 2.5}
	circle2 := Circle{Radius: 4.0}
	triangle1 := Triangle{A: 3.0, B: 4.0, C: 5.0} // 直角三角形
	
	// 单独打印每个形状的信息
	fmt.Println("各个形状的详细信息:")
	printShapeInfo(rect1)
	printShapeInfo(rect2)
	printShapeInfo(circle1)
	printShapeInfo(circle2)
	printShapeInfo(triangle1)
	
	// 使用切片存储不同类型的形状（多态性演示）
	shapes := []Shape{rect1, rect2, circle1, circle2, triangle1}
	
	fmt.Println("=== 批量处理演示 ===")
	fmt.Printf("形状总数: %d\n", len(shapes))
	fmt.Printf("总面积: %.2f\n", calculateTotalArea(shapes))
	fmt.Printf("总周长: %.2f\n", calculateTotalPerimeter(shapes))
	
	// 演示接口的多态性
	fmt.Println("\n=== 多态性演示 ===")
	for i, shape := range shapes {
		fmt.Printf("形状 %d: %v, 面积=%.2f, 周长=%.2f\n", 
			i+1, shape, shape.Area(), shape.Perimeter())
	}
	
	// 演示类型断言
	fmt.Println("\n=== 类型断言演示 ===")
	for _, shape := range shapes {
		switch s := shape.(type) {
		case Rectangle:
			fmt.Printf("这是一个矩形，宽高比为: %.2f\n", s.Width/s.Height)
		case Circle:
			fmt.Printf("这是一个圆形，直径为: %.2f\n", 2*s.Radius)
		case Triangle:
			fmt.Printf("这是一个三角形，最长边为: %.2f\n", math.Max(math.Max(s.A, s.B), s.C))
		}
	}
}
