package main

import "fmt"

// incrementByTen 接收一个整数指针作为参数，将指针指向的值增加10
func incrementByTen(ptr *int) {
	*ptr += 10
}

func main() {
	// 定义一个整数变量
	num := 5
	fmt.Printf("修改前的值: %d\n", num)
	
	// 调用函数，传入变量的地址
	incrementByTen(&num)
	
	// 输出修改后的值
	fmt.Printf("修改后的值: %d\n", num)
	
	// 演示多次调用
	fmt.Println("\n演示多次调用:")
	for i := 0; i < 3; i++ {
		fmt.Printf("第%d次调用前: %d\n", i+1, num)
		incrementByTen(&num)
		fmt.Printf("第%d次调用后: %d\n", i+1, num)
	}
}
