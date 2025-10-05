package main

import (
	"fmt"
	"time"
)

// Person 基础人员结构体
type Person struct {
	Name string
	Age  int
}

// GetInfo 获取Person的基本信息
func (p Person) GetInfo() string {
	return fmt.Sprintf("姓名: %s, 年龄: %d", p.Name, p.Age)
}

// Greet Person的问候方法
func (p Person) Greet() string {
	return fmt.Sprintf("你好，我是%s", p.Name)
}

// IsAdult 判断是否成年
func (p Person) IsAdult() bool {
	return p.Age >= 18
}

// Employee 员工结构体，组合了Person
type Employee struct {
	Person     // 嵌入Person结构体（组合）
	EmployeeID string
	Department string
	Salary     float64
	HireDate   time.Time
}

// PrintInfo 实现Employee的信息打印方法
func (e Employee) PrintInfo() {
	fmt.Println("=== 员工信息 ===")
	fmt.Printf("员工ID: %s\n", e.EmployeeID)
	fmt.Printf("%s\n", e.GetInfo()) // 调用嵌入的Person的方法
	fmt.Printf("部门: %s\n", e.Department)
	fmt.Printf("薪资: ¥%.2f\n", e.Salary)
	fmt.Printf("入职日期: %s\n", e.HireDate.Format("2006-01-02"))
	fmt.Printf("工作年限: %.1f年\n", e.GetWorkYears())
	fmt.Printf("成年状态: %s\n", e.getAdultStatus())
	fmt.Println()
}

// GetWorkYears 计算工作年限
func (e Employee) GetWorkYears() float64 {
	return time.Since(e.HireDate).Hours() / (24 * 365)
}

// getAdultStatus 获取成年状态描述
func (e Employee) getAdultStatus() string {
	if e.IsAdult() { // 调用嵌入的Person的方法
		return "已成年"
	}
	return "未成年"
}

// GetFullInfo 获取完整信息
func (e Employee) GetFullInfo() string {
	return fmt.Sprintf("%s, 员工ID: %s, 部门: %s", e.GetInfo(), e.EmployeeID, e.Department)
}

// Greet 重写Person的Greet方法
func (e Employee) Greet() string {
	return fmt.Sprintf("你好，我是%s，来自%s部门", e.Name, e.Department)
}

// Manager 经理结构体，组合了Employee
type Manager struct {
	Employee                // 嵌入Employee结构体
	TeamSize     int        // 团队规模
	Subordinates []Employee // 下属员工列表
}

// PrintInfo 重写Manager的信息打印方法
func (m Manager) PrintInfo() {
	fmt.Println("=== 经理信息 ===")
	fmt.Printf("经理ID: %s\n", m.EmployeeID)
	fmt.Printf("%s\n", m.GetInfo())
	fmt.Printf("部门: %s\n", m.Department)
	fmt.Printf("薪资: ¥%.2f\n", m.Salary)
	fmt.Printf("入职日期: %s\n", m.HireDate.Format("2006-01-02"))
	fmt.Printf("团队规模: %d人\n", m.TeamSize)
	fmt.Printf("直接下属: %d人\n", len(m.Subordinates))
	fmt.Println()
}

// AddSubordinate 添加下属
func (m *Manager) AddSubordinate(emp Employee) {
	m.Subordinates = append(m.Subordinates, emp)
	m.TeamSize = len(m.Subordinates)
}

// ListSubordinates 列出所有下属
func (m Manager) ListSubordinates() {
	fmt.Printf("%s的团队成员:\n", m.Name)
	for i, sub := range m.Subordinates {
		fmt.Printf("  %d. %s (ID: %s)\n", i+1, sub.Name, sub.EmployeeID)
	}
	fmt.Println()
}

// Greet 重写Greet方法
func (m Manager) Greet() string {
	return fmt.Sprintf("你好，我是%s，%s部门经理，管理%d人的团队", m.Name, m.Department, m.TeamSize)
}

func main() {
	fmt.Println("=== 组合演示程序 ===\n")
	
	// 创建Person实例
	person := Person{
		Name: "张三",
		Age:  25,
	}
	
	fmt.Println("基础Person信息:")
	fmt.Println(person.GetInfo())
	fmt.Println(person.Greet())
	fmt.Printf("是否成年: %t\n\n", person.IsAdult())
	
	// 创建Employee实例
	employee1 := Employee{
		Person: Person{
			Name: "李四",
			Age:  28,
		},
		EmployeeID: "EMP001",
		Department: "技术部",
		Salary:     8000.00,
		HireDate:   time.Date(2022, 3, 15, 0, 0, 0, 0, time.Local),
	}
	
	employee2 := Employee{
		Person: Person{
			Name: "王五",
			Age:  26,
		},
		EmployeeID: "EMP002",
		Department: "技术部",
		Salary:     7500.00,
		HireDate:   time.Date(2022, 6, 1, 0, 0, 0, 0, time.Local),
	}
	
	employee3 := Employee{
		Person: Person{
			Name: "赵六",
			Age:  24,
		},
		EmployeeID: "EMP003",
		Department: "技术部",
		Salary:     7000.00,
		HireDate:   time.Date(2023, 1, 10, 0, 0, 0, 0, time.Local),
	}
	
	// 打印员工信息
	employee1.PrintInfo()
	employee2.PrintInfo()
	employee3.PrintInfo()
	
	// 创建Manager实例
	manager := Manager{
		Employee: Employee{
			Person: Person{
				Name: "陈经理",
				Age:  35,
			},
			EmployeeID: "MGR001",
			Department: "技术部",
			Salary:     15000.00,
			HireDate:   time.Date(2020, 1, 1, 0, 0, 0, 0, time.Local),
		},
		TeamSize: 0,
	}
	
	// 添加下属
	manager.AddSubordinate(employee1)
	manager.AddSubordinate(employee2)
	manager.AddSubordinate(employee3)
	
	// 打印经理信息
	manager.PrintInfo()
	manager.ListSubordinates()
	
	// 演示方法重写
	fmt.Println("=== 方法重写演示 ===")
	fmt.Println("Person问候:", person.Greet())
	fmt.Println("Employee问候:", employee1.Greet())
	fmt.Println("Manager问候:", manager.Greet())
	
	// 演示组合的优势：可以直接访问嵌入类型的字段和方法
	fmt.Println("\n=== 组合访问演示 ===")
	fmt.Printf("直接访问Manager的Name: %s\n", manager.Name)
	fmt.Printf("直接访问Manager的Age: %d\n", manager.Age)
	fmt.Printf("调用嵌入方法IsAdult(): %t\n", manager.IsAdult())
	fmt.Printf("获取完整信息: %s\n", manager.GetFullInfo())
}
