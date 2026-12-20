package company

import (
	"bufio"
	"fmt"
	"os"
)

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Full-time | ID: %d | Name: %s | Monthly salary: %.2f",
		e.ID, e.Name, e.MonthlySalary)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (e PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Part-time | ID: %d | Name: %s | Hourly rate: %.2f | Hours: %.2f | Total: %.2f",
		e.ID, e.Name, e.HourlyRate, e.HoursWorked, e.HourlyRate*e.HoursWorked)
}

type Company struct {
	Employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{Employees: make(map[uint64]Employee)}
}

func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.Employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}
	c.Employees[id] = e
	return nil
}

func (c *Company) ListEmployees() {
	if len(c.Employees) == 0 {
		fmt.Println("No employees found.")
		return
	}
	for _, employee := range c.Employees {
		fmt.Println(employee.GetDetails())
	}
}

func Run() {
	company := NewCompany()
	_ = company.AddEmployee(1, FullTimeEmployee{ID: 1, Name: "Ayan", MonthlySalary: 350000})
	_ = company.AddEmployee(2, PartTimeEmployee{ID: 2, Name: "Dana", HourlyRate: 2500, HoursWorked: 60})

	fmt.Println("\n=== Company ===")
	company.ListEmployees()
	fmt.Print("Press Enter to return to the menu...")
	reader := bufio.NewReader(os.Stdin)
	_, _ = reader.ReadString('\n')
}
