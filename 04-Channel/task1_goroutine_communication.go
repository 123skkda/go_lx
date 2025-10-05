package main

import (
	"fmt"
	"sync"
	"time"
)

// producer 生产者协程，生成从1到10的整数并发送到通道
func producer(ch chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	defer close(ch) // 发送完毕后关闭通道
	
	fmt.Println("生产者开始工作...")
	for i := 1; i <= 10; i++ {
		fmt.Printf("生产者发送: %d\n", i)
		ch <- i // 发送数据到通道
		time.Sleep(200 * time.Millisecond) // 模拟生产时间
	}
	fmt.Println("生产者工作完成")
}

// consumer 消费者协程，从通道接收整数并打印
func consumer(ch <-chan int, wg *sync.WaitGroup) {
	defer wg.Done()
	
	fmt.Println("消费者开始工作...")
	for {
		value, ok := <-ch // 从通道接收数据
		if !ok {
			// 通道已关闭且没有更多数据
			fmt.Println("通道已关闭，消费者停止工作")
			break
		}
		fmt.Printf("消费者接收: %d\n", value)
		time.Sleep(300 * time.Millisecond) // 模拟处理时间
	}
	fmt.Println("消费者工作完成")
}

// 演示使用range遍历通道的消费者
func consumerWithRange(ch <-chan int, wg *sync.WaitGroup) {
	defer wg.Done()
	
	fmt.Println("Range消费者开始工作...")
	for value := range ch { // 使用range自动处理通道关闭
		fmt.Printf("Range消费者接收: %d\n", value)
		time.Sleep(250 * time.Millisecond)
	}
	fmt.Println("Range消费者工作完成")
}

// 演示多个生产者和消费者
func multiProducerConsumer() {
	fmt.Println("\n=== 多生产者多消费者演示 ===")
	
	ch := make(chan int, 5) // 带缓冲的通道
	var wg sync.WaitGroup
	
	// 启动2个生产者
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 1; i <= 5; i++ {
			ch <- i * 10 // 生产者1发送10, 20, 30, 40, 50
			fmt.Printf("生产者1发送: %d\n", i*10)
			time.Sleep(100 * time.Millisecond)
		}
	}()
	
	go func() {
		defer wg.Done()
		for i := 1; i <= 5; i++ {
			ch <- i * 100 // 生产者2发送100, 200, 300, 400, 500
			fmt.Printf("生产者2发送: %d\n", i*100)
			time.Sleep(150 * time.Millisecond)
		}
	}()
	
	// 等待所有生产者完成，然后关闭通道
	go func() {
		wg.Wait()
		close(ch)
		fmt.Println("所有生产者完成，通道已关闭")
	}()
	
	// 启动2个消费者
	var consumerWg sync.WaitGroup
	consumerWg.Add(2)
	
	go func() {
		defer consumerWg.Done()
		for value := range ch {
			fmt.Printf("消费者A接收: %d\n", value)
			time.Sleep(200 * time.Millisecond)
		}
	}()
	
	go func() {
		defer consumerWg.Done()
		for value := range ch {
			fmt.Printf("消费者B接收: %d\n", value)
			time.Sleep(180 * time.Millisecond)
		}
	}()
	
	consumerWg.Wait()
	fmt.Println("多生产者多消费者演示完成")
}

// 演示双向通信
func bidirectionalCommunication() {
	fmt.Println("\n=== 双向通信演示 ===")
	
	requestCh := make(chan int)
	responseCh := make(chan string)
	
	// 服务器协程
	go func() {
		for request := range requestCh {
			response := fmt.Sprintf("处理请求: %d, 结果: %d", request, request*request)
			responseCh <- response
		}
		close(responseCh)
	}()
	
	// 客户端协程
	go func() {
		for i := 1; i <= 5; i++ {
			requestCh <- i
			response := <-responseCh
			fmt.Printf("客户端收到响应: %s\n", response)
		}
		close(requestCh)
	}()
	
	time.Sleep(2 * time.Second) // 等待完成
}

func main() {
	fmt.Println("=== 协程间通信演示程序 ===\n")
	
	// 基本的生产者-消费者模式
	fmt.Println("=== 基本生产者-消费者模式 ===")
	ch := make(chan int) // 创建无缓冲通道
	var wg sync.WaitGroup
	
	wg.Add(2)
	go producer(ch, &wg)
	go consumer(ch, &wg)
	
	wg.Wait()
	
	// 使用range的消费者
	fmt.Println("\n=== 使用Range的消费者 ===")
	ch2 := make(chan int)
	var wg2 sync.WaitGroup
	
	wg2.Add(2)
	go producer(ch2, &wg2)
	go consumerWithRange(ch2, &wg2)
	
	wg2.Wait()
	
	// 多生产者多消费者
	multiProducerConsumer()
	
	// 双向通信
	bidirectionalCommunication()
	
	fmt.Println("\n程序执行完毕")
}
