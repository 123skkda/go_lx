package main

import (
	"fmt"
	"sync"
	"time"
)

// printOddNumbers 打印从1到10的奇数
func printOddNumbers(wg *sync.WaitGroup) {
	defer wg.Done() // 确保在函数结束时调用Done()
	
	fmt.Println("奇数协程开始执行...")
	for i := 1; i <= 10; i += 2 {
		fmt.Printf("奇数: %d\n", i)
		time.Sleep(100 * time.Millisecond) // 添加小延迟以便观察并发效果
	}
	fmt.Println("奇数协程执行完毕")
}

// printEvenNumbers 打印从2到10的偶数
func printEvenNumbers(wg *sync.WaitGroup) {
	defer wg.Done() // 确保在函数结束时调用Done()
	
	fmt.Println("偶数协程开始执行...")
	for i := 2; i <= 10; i += 2 {
		fmt.Printf("偶数: %d\n", i)
		time.Sleep(120 * time.Millisecond) // 添加不同的延迟以便观察并发效果
	}
	fmt.Println("偶数协程执行完毕")
}

func main() {
	fmt.Println("程序开始执行...")
	
	// 使用WaitGroup来等待所有协程完成
	var wg sync.WaitGroup
	
	// 启动两个协程
	wg.Add(2) // 告诉WaitGroup我们要等待2个协程
	
	// 启动奇数协程
	go printOddNumbers(&wg)
	
	// 启动偶数协程
	go printEvenNumbers(&wg)
	
	// 等待所有协程完成
	wg.Wait()
	
	fmt.Println("所有协程执行完毕，程序结束")
}
