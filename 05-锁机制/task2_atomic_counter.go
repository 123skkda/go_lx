package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// AtomicCounter 使用原子操作的无锁计数器
type AtomicCounter struct {
	value int64 // 使用int64以支持原子操作
}

// Increment 原子地增加计数器
func (c *AtomicCounter) Increment() {
	atomic.AddInt64(&c.value, 1)
}

// IncrementBy 原子地增加指定值
func (c *AtomicCounter) IncrementBy(delta int64) {
	atomic.AddInt64(&c.value, delta)
}

// Decrement 原子地减少计数器
func (c *AtomicCounter) Decrement() {
	atomic.AddInt64(&c.value, -1)
}

// GetValue 原子地获取计数器值
func (c *AtomicCounter) GetValue() int64 {
	return atomic.LoadInt64(&c.value)
}

// Reset 原子地重置计数器
func (c *AtomicCounter) Reset() {
	atomic.StoreInt64(&c.value, 0)
}

// CompareAndSwap 原子地比较并交换
func (c *AtomicCounter) CompareAndSwap(old, new int64) bool {
	return atomic.CompareAndSwapInt64(&c.value, old, new)
}

// Swap 原子地交换值并返回旧值
func (c *AtomicCounter) Swap(new int64) int64 {
	return atomic.SwapInt64(&c.value, new)
}

// MutexCounter 使用互斥锁的计数器（用于性能对比）
type MutexCounter struct {
	mu    sync.Mutex
	value int64
}

func (c *MutexCounter) Increment() {
	c.mu.Lock()
	c.value++
	c.mu.Unlock()
}

func (c *MutexCounter) GetValue() int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.value
}

// 原子操作工作协程
func atomicWorker(id int, counter *AtomicCounter, iterations int, wg *sync.WaitGroup) {
	defer wg.Done()
	
	fmt.Printf("原子操作协程 %d 开始，将执行 %d 次递增\n", id, iterations)
	
	for i := 0; i < iterations; i++ {
		counter.Increment()
		
		// 偶尔打印进度
		if (i+1)%200 == 0 {
			fmt.Printf("原子协程 %d 已完成 %d 次递增，当前值: %d\n", 
				id, i+1, counter.GetValue())
		}
	}
	
	fmt.Printf("原子操作协程 %d 完成\n", id)
}

// 互斥锁工作协程
func mutexWorker(id int, counter *MutexCounter, iterations int, wg *sync.WaitGroup) {
	defer wg.Done()
	
	for i := 0; i < iterations; i++ {
		counter.Increment()
	}
}

// 演示各种原子操作
func demonstrateAtomicOperations() {
	fmt.Println("\n=== 原子操作演示 ===")
	
	counter := &AtomicCounter{}
	
	// 基本操作
	fmt.Println("初始值:", counter.GetValue())
	
	counter.Increment()
	fmt.Println("递增后:", counter.GetValue())
	
	counter.IncrementBy(10)
	fmt.Println("增加10后:", counter.GetValue())
	
	counter.Decrement()
	fmt.Println("递减后:", counter.GetValue())
	
	// 交换操作
	oldValue := counter.Swap(100)
	fmt.Printf("交换操作: 旧值=%d, 新值=%d\n", oldValue, counter.GetValue())
	
	// 比较并交换
	success := counter.CompareAndSwap(100, 200)
	fmt.Printf("比较并交换(100->200): 成功=%t, 当前值=%d\n", success, counter.GetValue())
	
	success = counter.CompareAndSwap(100, 300)
	fmt.Printf("比较并交换(100->300): 成功=%t, 当前值=%d\n", success, counter.GetValue())
	
	counter.Reset()
	fmt.Println("重置后:", counter.GetValue())
}

// 性能对比测试
func performanceComparison() {
	fmt.Println("\n=== 性能对比测试 ===")
	
	const goroutineCount = 10
	const iterationsPerGoroutine = 100000
	const expectedTotal = goroutineCount * iterationsPerGoroutine
	
	// 测试原子操作性能
	fmt.Println("测试原子操作性能...")
	atomicCounter := &AtomicCounter{}
	var atomicWg sync.WaitGroup
	
	atomicStart := time.Now()
	
	for i := 1; i <= goroutineCount; i++ {
		atomicWg.Add(1)
		go func() {
			defer atomicWg.Done()
			for j := 0; j < iterationsPerGoroutine; j++ {
				atomicCounter.Increment()
			}
		}()
	}
	
	atomicWg.Wait()
	atomicDuration := time.Since(atomicStart)
	atomicResult := atomicCounter.GetValue()
	
	// 测试互斥锁性能
	fmt.Println("测试互斥锁性能...")
	mutexCounter := &MutexCounter{}
	var mutexWg sync.WaitGroup
	
	mutexStart := time.Now()
	
	for i := 1; i <= goroutineCount; i++ {
		mutexWg.Add(1)
		go mutexWorker(i, mutexCounter, iterationsPerGoroutine, &mutexWg)
	}
	
	mutexWg.Wait()
	mutexDuration := time.Since(mutexStart)
	mutexResult := mutexCounter.GetValue()
	
	// 输出对比结果
	fmt.Printf("\n性能对比结果:\n")
	fmt.Printf("协程数: %d, 每协程操作数: %d, 总操作数: %d\n", 
		goroutineCount, iterationsPerGoroutine, expectedTotal)
	fmt.Printf("\n原子操作:\n")
	fmt.Printf("  结果: %d (正确: %t)\n", atomicResult, atomicResult == expectedTotal)
	fmt.Printf("  耗时: %v\n", atomicDuration)
	fmt.Printf("  每秒操作数: %.0f\n", float64(expectedTotal)/atomicDuration.Seconds())
	
	fmt.Printf("\n互斥锁:\n")
	fmt.Printf("  结果: %d (正确: %t)\n", mutexResult, mutexResult == expectedTotal)
	fmt.Printf("  耗时: %v\n", mutexDuration)
	fmt.Printf("  每秒操作数: %.0f\n", float64(expectedTotal)/mutexDuration.Seconds())
	
	if atomicDuration < mutexDuration {
		speedup := float64(mutexDuration) / float64(atomicDuration)
		fmt.Printf("\n原子操作比互斥锁快 %.2fx\n", speedup)
	} else {
		slowdown := float64(atomicDuration) / float64(mutexDuration)
		fmt.Printf("\n互斥锁比原子操作快 %.2fx\n", slowdown)
	}
}

// 演示原子操作的高级用法
func demonstrateAdvancedAtomic() {
	fmt.Println("\n=== 高级原子操作演示 ===")
	
	// 使用原子操作实现自旋锁
	var spinLock int32
	var sharedResource int
	var wg sync.WaitGroup
	
	// 获取自旋锁
	acquireSpinLock := func() {
		for !atomic.CompareAndSwapInt32(&spinLock, 0, 1) {
			// 自旋等待
		}
	}
	
	// 释放自旋锁
	releaseSpinLock := func() {
		atomic.StoreInt32(&spinLock, 0)
	}
	
	// 使用自旋锁保护共享资源
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			
			acquireSpinLock()
			fmt.Printf("协程 %d 获得锁，修改共享资源\n", id)
			sharedResource++
			time.Sleep(100 * time.Millisecond) // 模拟工作
			fmt.Printf("协程 %d 释放锁，共享资源值: %d\n", id, sharedResource)
			releaseSpinLock()
		}(i)
	}
	
	wg.Wait()
	fmt.Printf("最终共享资源值: %d\n", sharedResource)
	
	// 演示原子指针操作
	fmt.Println("\n原子指针操作演示:")
	var atomicPtr atomic.Value
	
	// 存储值
	atomicPtr.Store("Hello")
	fmt.Printf("存储的值: %v\n", atomicPtr.Load())
	
	// 在协程中修改
	go func() {
		time.Sleep(500 * time.Millisecond)
		atomicPtr.Store("World")
		fmt.Println("协程修改了原子值")
	}()
	
	// 主协程读取
	for i := 0; i < 10; i++ {
		fmt.Printf("读取值: %v\n", atomicPtr.Load())
		time.Sleep(100 * time.Millisecond)
	}
}

func main() {
	fmt.Println("=== 原子操作计数器演示程序 ===\n")
	
	const goroutineCount = 10
	const iterationsPerGoroutine = 1000
	const expectedTotal = int64(goroutineCount * iterationsPerGoroutine)
	
	fmt.Printf("启动 %d 个协程，每个协程递增 %d 次\n", goroutineCount, iterationsPerGoroutine)
	fmt.Printf("期望的最终结果: %d\n\n", expectedTotal)
	
	// 使用原子操作计数器
	fmt.Println("=== 使用原子操作的无锁计数器 ===")
	atomicCounter := &AtomicCounter{}
	var wg sync.WaitGroup
	
	startTime := time.Now()
	
	// 启动多个协程
	for i := 1; i <= goroutineCount; i++ {
		wg.Add(1)
		go atomicWorker(i, atomicCounter, iterationsPerGoroutine, &wg)
	}
	
	// 等待所有协程完成
	wg.Wait()
	
	elapsed := time.Since(startTime)
	result := atomicCounter.GetValue()
	
	fmt.Printf("\n原子计数器最终结果: %d\n", result)
	fmt.Printf("期望结果: %d\n", expectedTotal)
	fmt.Printf("结果正确: %t\n", result == expectedTotal)
	fmt.Printf("执行时间: %v\n", elapsed)
	fmt.Printf("每秒操作数: %.0f\n", float64(expectedTotal)/elapsed.Seconds())
	
	// 演示各种原子操作
	demonstrateAtomicOperations()
	
	// 性能对比
	performanceComparison()
	
	// 高级原子操作演示
	demonstrateAdvancedAtomic()
	
	fmt.Println("\n程序执行完毕")
}
