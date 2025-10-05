# Go语言学习作业

本项目包含了Go语言的核心概念学习作业，每个文件夹对应一个重要的Go语言特性。

## 项目结构

```
go_lx/
├── 01-指针/                    # 指针相关作业
├── 02-Goroutine/              # 协程相关作业
├── 03-面向对象/               # 面向对象编程作业
├── 04-Channel/                # 通道相关作业
├── 05-锁机制/                 # 并发安全机制作业
└── README.md                  # 项目说明文档
```

## 各章节内容

### 01-指针
- **task1_pointer_increment.go**: 指针基础使用，函数接收整数指针并修改值
- **task2_slice_pointer.go**: 切片指针操作，修改切片中的元素

### 02-Goroutine
- **task1_odd_even_goroutines.go**: 协程并发执行，分别打印奇数和偶数
- **task2_task_scheduler.go**: 任务调度器，并发执行任务并统计执行时间

### 03-面向对象
- **task1_shape_interface.go**: 接口定义与实现，Shape接口及其具体实现
- **task2_composition.go**: 结构体组合，Person和Employee的组合关系

### 04-Channel
- **task1_goroutine_communication.go**: 协程间通信，使用通道传递数据
- **task2_buffered_channel.go**: 带缓冲通道，生产者-消费者模式

### 05-锁机制
- **task1_mutex_counter.go**: 互斥锁使用，保护共享计数器
- **task2_atomic_counter.go**: 原子操作，无锁并发编程

## 运行方式

每个Go文件都可以独立运行：

```bash
# 进入对应目录
cd 01-指针

# 运行指定文件
go run task1_pointer_increment.go
go run task2_slice_pointer.go
```

或者直接运行：

```bash
go run 01-指针/task1_pointer_increment.go
go run 02-Goroutine/task1_odd_even_goroutines.go
# ... 其他文件
```

## 学习目标

通过这些作业，你将掌握：

1. **指针**: 理解指针的概念，掌握指针的使用方法
2. **Goroutine**: 学会使用协程进行并发编程
3. **面向对象**: 掌握Go语言的接口和组合特性
4. **Channel**: 理解通道的使用，掌握协程间通信
5. **锁机制**: 学会使用各种同步机制保证并发安全

## 注意事项

- 所有代码都包含详细的注释和示例
- 每个程序都有完整的演示和测试用例
- 建议按顺序学习，循序渐进
- 可以修改代码参数来观察不同的运行效果

## 扩展学习

完成基础作业后，可以尝试：

1. 修改协程数量和工作量，观察性能变化
2. 实现更复杂的数据结构和算法
3. 结合多个概念创建综合性项目
4. 添加错误处理和日志记录
5. 编写单元测试

祝学习愉快！🚀
