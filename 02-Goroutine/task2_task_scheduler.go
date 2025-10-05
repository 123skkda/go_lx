package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// Task 表示一个任务
type Task struct {
	ID   int
	Name string
	Func func() interface{}
}

// TaskResult 表示任务执行结果
type TaskResult struct {
	TaskID      int
	TaskName    string
	Result      interface{}
	Duration    time.Duration
	StartTime   time.Time
	EndTime     time.Time
}

// TaskScheduler 任务调度器
type TaskScheduler struct {
	tasks   []Task
	results []TaskResult
	mutex   sync.Mutex
	wg      sync.WaitGroup
}

// NewTaskScheduler 创建新的任务调度器
func NewTaskScheduler() *TaskScheduler {
	return &TaskScheduler{
		tasks:   make([]Task, 0),
		results: make([]TaskResult, 0),
	}
}

// AddTask 添加任务到调度器
func (ts *TaskScheduler) AddTask(task Task) {
	ts.tasks = append(ts.tasks, task)
}

// executeTask 执行单个任务
func (ts *TaskScheduler) executeTask(task Task) {
	defer ts.wg.Done()
	
	startTime := time.Now()
	fmt.Printf("协程 %d 开始执行任务: %s\n", task.ID, task.Name)
	
	// 执行任务
	result := task.Func()
	
	endTime := time.Now()
	duration := endTime.Sub(startTime)
	
	// 线程安全地保存结果
	ts.mutex.Lock()
	ts.results = append(ts.results, TaskResult{
		TaskID:    task.ID,
		TaskName:  task.Name,
		Result:    result,
		Duration:  duration,
		StartTime: startTime,
		EndTime:   endTime,
	})
	ts.mutex.Unlock()
	
	fmt.Printf("协程 %d 完成任务: %s，耗时: %v\n", task.ID, task.Name, duration)
}

// Run 并发执行所有任务
func (ts *TaskScheduler) Run() {
	fmt.Printf("开始执行 %d 个任务...\n", len(ts.tasks))
	
	ts.wg.Add(len(ts.tasks))
	
	// 启动协程执行每个任务
	for _, task := range ts.tasks {
		go ts.executeTask(task)
	}
	
	// 等待所有任务完成
	ts.wg.Wait()
	
	fmt.Println("所有任务执行完毕")
}

// PrintResults 打印执行结果统计
func (ts *TaskScheduler) PrintResults() {
	fmt.Println("\n=== 任务执行结果统计 ===")
	
	var totalDuration time.Duration
	for _, result := range ts.results {
		fmt.Printf("任务 %d (%s): 结果=%v, 耗时=%v\n", 
			result.TaskID, result.TaskName, result.Result, result.Duration)
		totalDuration += result.Duration
	}
	
	fmt.Printf("\n总任务数: %d\n", len(ts.results))
	fmt.Printf("总耗时: %v\n", totalDuration)
	fmt.Printf("平均耗时: %v\n", totalDuration/time.Duration(len(ts.results)))
}

// 示例任务函数
func calculateSum(n int) func() interface{} {
	return func() interface{} {
		time.Sleep(time.Duration(rand.Intn(1000)) * time.Millisecond) // 模拟计算时间
		sum := 0
		for i := 1; i <= n; i++ {
			sum += i
		}
		return sum
	}
}

func calculateFactorial(n int) func() interface{} {
	return func() interface{} {
		time.Sleep(time.Duration(rand.Intn(800)) * time.Millisecond) // 模拟计算时间
		factorial := 1
		for i := 1; i <= n; i++ {
			factorial *= i
		}
		return factorial
	}
}

func generateRandomNumber() func() interface{} {
	return func() interface{} {
		time.Sleep(time.Duration(rand.Intn(500)) * time.Millisecond) // 模拟计算时间
		return rand.Intn(1000)
	}
}

func main() {
	// 设置随机种子
	rand.Seed(time.Now().UnixNano())
	
	// 创建任务调度器
	scheduler := NewTaskScheduler()
	
	// 添加各种任务
	scheduler.AddTask(Task{ID: 1, Name: "计算1到100的和", Func: calculateSum(100)})
	scheduler.AddTask(Task{ID: 2, Name: "计算5的阶乘", Func: calculateFactorial(5)})
	scheduler.AddTask(Task{ID: 3, Name: "生成随机数", Func: generateRandomNumber()})
	scheduler.AddTask(Task{ID: 4, Name: "计算1到50的和", Func: calculateSum(50)})
	scheduler.AddTask(Task{ID: 5, Name: "计算7的阶乘", Func: calculateFactorial(7)})
	scheduler.AddTask(Task{ID: 6, Name: "生成随机数", Func: generateRandomNumber()})
	scheduler.AddTask(Task{ID: 7, Name: "计算1到200的和", Func: calculateSum(200)})
	
	// 记录总开始时间
	totalStartTime := time.Now()
	
	// 执行所有任务
	scheduler.Run()
	
	// 记录总结束时间
	totalEndTime := time.Now()
	
	// 打印结果
	scheduler.PrintResults()
	
	fmt.Printf("\n程序总执行时间: %v\n", totalEndTime.Sub(totalStartTime))
}
