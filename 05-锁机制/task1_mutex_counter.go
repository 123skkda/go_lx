package main

import (
	"fmt"
	"sync"
	"time"
)

// SafeCounter 使用互斥锁保护的安全计数器
type SafeCounter struct {
	mu    sync.Mutex // 互斥锁
	value int        // 计数器值
}

// Increment 安全地增加计数器
func (c *SafeCounter) Increment() {
	c.mu.Lock()   // 获取锁
	c.value++     // 修改共享数据
	c.mu.Unlock() // 释放锁
}

// IncrementN 安全地增加计数器N次
func (c *SafeCounter) IncrementN(n int) {
	c.mu.Lock()
	defer c.mu.Unlock() // 使用defer确保锁被释放
	
	for i := 0; i < n; i++ {
		c.value++
	}
}

// GetValue 安全地获取计数器值
func (c *SafeCounter) GetValue() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.value
}

// Reset 重置计数器
func (c *SafeCounter) Reset() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.value = 0
}

// UnsafeCounter 不使用锁的不安全计数器（用于对比）
type UnsafeCounter struct {
	value int
}

// Increment 不安全的增加计数器
func (c *UnsafeCounter) Increment() {
	c.value++ // 没有锁保护的并发访问
}

// GetValue 获取计数器值
func (c *UnsafeCounter) GetValue() int {
	return c.value
}

// 工作协程函数
func worker(id int, counter *SafeCounter, iterations int, wg *sync.WaitGroup) {
	defer wg.Done()
	
	fmt.Printf("工作协程 %d 开始，将执行 %d 次递增\n", id, iterations)
	
	for i := 0; i < iterations; i++ {
		counter.Increment()
		
		// 偶尔打印进度
		if (i+1)%200 == 0 {
			fmt.Printf("协程 %d 已完成 %d 次递增\n", id, i+1)
		}
	}
	
	fmt.Printf("工作协程 %d 完成\n", id)
}

// 不安全的工作协程函数
func unsafeWorker(id int, counter *UnsafeCounter, iterations int, wg *sync.WaitGroup) {
	defer wg.Done()
	
	for i := 0; i < iterations; i++ {
		counter.Increment()
	}
}

// 演示读写锁的使用
type SafeMap struct {
	mu   sync.RWMutex
	data map[string]int
}

func NewSafeMap() *SafeMap {
	return &SafeMap{
		data: make(map[string]int),
	}
}

func (sm *SafeMap) Set(key string, value int) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	sm.data[key] = value
}

func (sm *SafeMap) Get(key string) (int, bool) {
	sm.mu.RLock() // 读锁
	defer sm.mu.RUnlock()
	value, ok := sm.data[key]
	return value, ok
}

func (sm *SafeMap) GetAll() map[string]int {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	
	// 创建副本以避免外部修改
	result := make(map[string]int)
	for k, v := range sm.data {
		result[k] = v
	}
	return result
}

func demonstrateRWMutex() {
	fmt.Println("\n=== 读写锁演示 ===")
	
	safeMap := NewSafeMap()
	var wg sync.WaitGroup
	
	// 启动写入协程
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 10; i++ {
			key := fmt.Sprintf("key%d", i)
			safeMap.Set(key, i*10)
			fmt.Printf("写入: %s = %d\n", key, i*10)
			time.Sleep(100 * time.Millisecond)
		}
	}()
	
	// 启动多个读取协程
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(readerID int) {
			defer wg.Done()
			for j := 0; j < 5; j++ {
				key := fmt.Sprintf("key%d", j*2)
				if value, ok := safeMap.Get(key); ok {
					fmt.Printf("读取者 %d: %s = %d\n", readerID, key, value)
				} else {
					fmt.Printf("读取者 %d: %s 不存在\n", readerID, key)
				}
				time.Sleep(150 * time.Millisecond)
			}
		}(i)
	}
	
	wg.Wait()
	
	fmt.Println("最终数据:", safeMap.GetAll())
}

func main() {
	fmt.Println("=== 互斥锁计数器演示程序 ===\n")
	
	const goroutineCount = 10
	const iterationsPerGoroutine = 1000
	const expectedTotal = goroutineCount * iterationsPerGoroutine
	
	// 测试安全计数器
	fmt.Printf("启动 %d 个协程，每个协程递增 %d 次\n", goroutineCount, iterationsPerGoroutine)
	fmt.Printf("期望的最终结果: %d\n\n", expectedTotal)
	
	// 使用安全计数器
	fmt.Println("=== 使用互斥锁的安全计数器 ===")
	safeCounter := &SafeCounter{}
	var wg sync.WaitGroup
	
	startTime := time.Now()
	
	// 启动多个协程
	for i := 1; i <= goroutineCount; i++ {
		wg.Add(1)
		go worker(i, safeCounter, iterationsPerGoroutine, &wg)
	}
	
	// 等待所有协程完成
	wg.Wait()
	
	safeElapsed := time.Since(startTime)
	safeResult := safeCounter.GetValue()
	
	fmt.Printf("\n安全计数器最终结果: %d\n", safeResult)
	fmt.Printf("期望结果: %d\n", expectedTotal)
	fmt.Printf("结果正确: %t\n", safeResult == expectedTotal)
	fmt.Printf("执行时间: %v\n", safeElapsed)
	
	// 对比：使用不安全计数器
	fmt.Println("\n=== 不使用锁的不安全计数器（对比） ===")
	unsafeCounter := &UnsafeCounter{}
	var unsafeWg sync.WaitGroup
	
	startTime = time.Now()
	
	for i := 1; i <= goroutineCount; i++ {
		unsafeWg.Add(1)
		go unsafeWorker(i, unsafeCounter, iterationsPerGoroutine, &unsafeWg)
	}
	
	unsafeWg.Wait()
	
	unsafeElapsed := time.Since(startTime)
	unsafeResult := unsafeCounter.GetValue()
	
	fmt.Printf("不安全计数器最终结果: %d\n", unsafeResult)
	fmt.Printf("期望结果: %d\n", expectedTotal)
	fmt.Printf("结果正确: %t\n", unsafeResult == expectedTotal)
	fmt.Printf("执行时间: %v\n", unsafeElapsed)
	
	if unsafeResult != expectedTotal {
		fmt.Printf("数据竞争导致丢失: %d 次递增\n", expectedTotal-unsafeResult)
	}
	
	// 演示批量操作
	fmt.Println("\n=== 批量操作演示 ===")
	safeCounter.Reset()
	
	var batchWg sync.WaitGroup
	batchWg.Add(goroutineCount)
	
	for i := 1; i <= goroutineCount; i++ {
		go func(id int) {
			defer batchWg.Done()
			safeCounter.IncrementN(iterationsPerGoroutine)
			fmt.Printf("协程 %d 批量递增 %d 次完成\n", id, iterationsPerGoroutine)
		}(i)
	}
	
	batchWg.Wait()
	
	fmt.Printf("批量操作最终结果: %d\n", safeCounter.GetValue())
	fmt.Printf("结果正确: %t\n", safeCounter.GetValue() == expectedTotal)
	
	// 演示读写锁
	demonstrateRWMutex()
	
	fmt.Println("\n程序执行完毕")
}
