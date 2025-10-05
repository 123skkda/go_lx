package main

import "fmt"

// multiplySliceByTwo 接收一个整数切片的指针，将切片中的每个元素乘以2
func multiplySliceByTwo(slicePtr *[]int) {
	// 通过指针访问切片，并修改每个元素
	for i := range *slicePtr {
		(*slicePtr)[i] *= 2
	}
}

// 另一种实现方式：直接传递切片（因为切片本身就是引用类型）
func multiplySliceByTwoAlternative(slice []int) {
	for i := range slice {
		slice[i] *= 2
	}
}

func main() {
	// 创建一个整数切片
	numbers := []int{1, 2, 3, 4, 5}
	fmt.Printf("原始切片: %v\n", numbers)
	
	// 方法1: 使用切片指针
	fmt.Println("\n使用切片指针的方法:")
	multiplySliceByTwo(&numbers)
	fmt.Printf("修改后的切片: %v\n", numbers)
	
	// 重置切片用于演示第二种方法
	numbers2 := []int{1, 2, 3, 4, 5}
	fmt.Printf("\n重新创建的切片: %v\n", numbers2)
	
	// 方法2: 直接传递切片（推荐方式）
	fmt.Println("使用直接传递切片的方法:")
	multiplySliceByTwoAlternative(numbers2)
	fmt.Printf("修改后的切片: %v\n", numbers2)
	
	// 演示空切片的处理
	fmt.Println("\n演示空切片的处理:")
	var emptySlice []int
	fmt.Printf("空切片处理前: %v\n", emptySlice)
	multiplySliceByTwo(&emptySlice)
	fmt.Printf("空切片处理后: %v\n", emptySlice)
	
	// 演示大切片的处理
	fmt.Println("\n演示大切片的处理:")
	bigSlice := make([]int, 10)
	for i := range bigSlice {
		bigSlice[i] = i + 1
	}
	fmt.Printf("大切片处理前: %v\n", bigSlice)
	multiplySliceByTwo(&bigSlice)
	fmt.Printf("大切片处理后: %v\n", bigSlice)
}
