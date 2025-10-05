package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// Producer 生产者结构体
type Producer struct {
	ID   int
	Name string
}

// Consumer 消费者结构体
type Consumer struct {
	ID   int
	Name string
}

// Product 产品结构体
type Product struct {
	ID          int
	ProducerID  int
	Value       int
	ProduceTime time.Time
}

// Produce 生产者生产产品
func (p Producer) Produce(ch chan<- Product, count int, wg *sync.WaitGroup) {
	defer wg.Done()
	
	fmt.Printf("生产者 %s 开始生产...\n", p.Name)
	
	for i := 1; i <= count; i++ {
		product := Product{
			ID:          i + (p.ID-1)*count, // 确保产品ID唯一
			ProducerID:  p.ID,
			Value:       rand.Intn(1000) + 1, // 随机值1-1000
			ProduceTime: time.Now(),
		}
		
		fmt.Printf("生产者 %s 生产产品 %d (值: %d)\n", p.Name, product.ID, product.Value)
		ch <- product // 发送到缓冲通道
		
		// 模拟生产时间
		time.Sleep(time.Duration(rand.Intn(200)+100) * time.Millisecond)
	}
	
	fmt.Printf("生产者 %s 完成生产\n", p.Name)
}

// Consume 消费者消费产品
func (c Consumer) Consume(ch <-chan Product, wg *sync.WaitGroup) {
	defer wg.Done()
	
	fmt.Printf("消费者 %s 开始消费...\n", c.Name)
	
	consumedCount := 0
	totalValue := 0
	
	for product := range ch {
		fmt.Printf("消费者 %s 消费产品 %d (值: %d, 来自生产者 %d)\n", 
			c.Name, product.ID, product.Value, product.ProducerID)
		
		consumedCount++
		totalValue += product.Value
		
		// 模拟消费时间
		time.Sleep(time.Duration(rand.Intn(300)+150) * time.Millisecond)
	}
	
	fmt.Printf("消费者 %s 完成消费，共消费 %d 个产品，总价值: %d\n", 
		c.Name, consumedCount, totalValue)
}

// 监控通道状态
func monitorChannel(ch chan Product, done <-chan bool) {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	
	for {
		select {
		case <-ticker.C:
			fmt.Printf("[监控] 通道当前缓冲区使用: %d/%d\n", len(ch), cap(ch))
		case <-done:
			fmt.Println("[监控] 监控结束")
			return
		}
	}
}

// 演示不同缓冲区大小的影响
func demonstrateBufferSizes() {
	fmt.Println("\n=== 缓冲区大小影响演示 ===")
	
	bufferSizes := []int{1, 5, 10, 20}
	
	for _, bufferSize := range bufferSizes {
		fmt.Printf("\n--- 缓冲区大小: %d ---\n", bufferSize)
		
		ch := make(chan Product, bufferSize)
		var wg sync.WaitGroup
		
		startTime := time.Now()
		
		// 1个生产者，1个消费者
		wg.Add(2)
		producer := Producer{ID: 1, Name: fmt.Sprintf("生产者(缓冲%d)", bufferSize)}
		consumer := Consumer{ID: 1, Name: fmt.Sprintf("消费者(缓冲%d)", bufferSize)}
		
		go producer.Produce(ch, 10, &wg)
		go func() {
			wg.Wait() // 等待生产者完成
			close(ch) // 关闭通道
		}()
		
		consumer.Consume(ch, &sync.WaitGroup{}) // 消费者不需要等待组
		
		duration := time.Since(startTime)
		fmt.Printf("缓冲区大小 %d 完成时间: %v\n", bufferSize, duration)
	}
}

func main() {
	// 设置随机种子
	rand.Seed(time.Now().UnixNano())
	
	fmt.Println("=== 带缓冲通道生产者-消费者演示 ===\n")
	
	// 创建带缓冲的通道，缓冲区大小为10
	const bufferSize = 10
	const producerCount = 3
	const consumerCount = 2
	const productsPerProducer = 20
	
	ch := make(chan Product, bufferSize)
	var producerWg sync.WaitGroup
	var consumerWg sync.WaitGroup
	
	// 启动监控协程
	monitorDone := make(chan bool)
	go monitorChannel(ch, monitorDone)
	
	fmt.Printf("创建缓冲通道，缓冲区大小: %d\n", bufferSize)
	fmt.Printf("启动 %d 个生产者，每个生产 %d 个产品\n", producerCount, productsPerProducer)
	fmt.Printf("启动 %d 个消费者\n\n", consumerCount)
	
	// 启动生产者协程
	producerWg.Add(producerCount)
	for i := 1; i <= producerCount; i++ {
		producer := Producer{
			ID:   i,
			Name: fmt.Sprintf("生产者-%d", i),
		}
		go producer.Produce(ch, productsPerProducer, &producerWg)
	}
	
	// 启动消费者协程
	consumerWg.Add(consumerCount)
	for i := 1; i <= consumerCount; i++ {
		consumer := Consumer{
			ID:   i,
			Name: fmt.Sprintf("消费者-%d", i),
		}
		go consumer.Consume(ch, &consumerWg)
	}
	
	// 等待所有生产者完成，然后关闭通道
	go func() {
		producerWg.Wait()
		close(ch)
		fmt.Println("\n所有生产者完成，通道已关闭")
	}()
	
	// 等待所有消费者完成
	consumerWg.Wait()
	
	// 停止监控
	close(monitorDone)
	
	fmt.Println("\n=== 主要演示完成 ===")
	
	// 演示不同缓冲区大小的影响
	demonstrateBufferSizes()
	
	// 演示缓冲通道的非阻塞特性
	fmt.Println("\n=== 缓冲通道非阻塞特性演示 ===")
	bufferedCh := make(chan int, 3)
	
	// 向缓冲通道发送数据（不会阻塞，直到缓冲区满）
	fmt.Println("向缓冲通道发送数据...")
	for i := 1; i <= 3; i++ {
		bufferedCh <- i
		fmt.Printf("发送: %d (缓冲区: %d/%d)\n", i, len(bufferedCh), cap(bufferedCh))
	}
	
	fmt.Println("尝试发送第4个数据（会阻塞）...")
	go func() {
		bufferedCh <- 4
		fmt.Println("第4个数据发送成功")
	}()
	
	time.Sleep(1 * time.Second)
	fmt.Println("从缓冲通道接收数据...")
	
	for i := 0; i < 4; i++ {
		value := <-bufferedCh
		fmt.Printf("接收: %d (缓冲区: %d/%d)\n", value, len(bufferedCh), cap(bufferedCh))
		time.Sleep(500 * time.Millisecond)
	}
	
	fmt.Println("\n程序执行完毕")
}
