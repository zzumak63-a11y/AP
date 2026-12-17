package company

import (
	"fmt"
	"sort"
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
	return fmt.Sprintf("Full-time | ID: %d | Name: %s | Monthly salary: %.2f", e.ID, e.Name, e.MonthlySalary)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (e PartTimeEmployee) GetDetails() string {
	pay := e.HourlyRate * e.HoursWorked
	return fmt.Sprintf("Part-time | ID: %d | Name: %s | Rate: %.2f | Hours: %.1f | Pay: %.2f",
		e.ID, e.Name, e.HourlyRate, e.HoursWorked, pay)
}

type Company struct {
	employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{employees: make(map[uint64]Employee)}
}
func (c *Company) AddEmployee(id uint64, e Employee) error {
	_, exists := c.employees[id]
	if exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}
	c.employees[id] = e
	return nil
}
func (c *Company) ListEmployees() {
	var ids []uint64
	for id := range c.employees {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })

	for _, id := range ids {
		fmt.Println(c.employees[id].GetDetails())
	}
}
func Run() {
	c := NewCompany()
	err := c.AddEmployee(1, FullTimeEmployee{ID: 1, Name: "Aigerim", MonthlySalary: 500000})
	if err != nil {
		fmt.Println("Error:", err)
	}
	err = c.AddEmployee(2, PartTimeEmployee{ID: 2, Name: "Dauren", HourlyRate: 2500, HoursWorked: 80})
	if err != nil {
		fmt.Println("Error:", err)
	}
	err = c.AddEmployee(1, FullTimeEmployee{ID: 1, Name: "Copy", MonthlySalary: 1})
	if err != nil {
		fmt.Println("Error:", err)
	}
	fmt.Println()
	fmt.Println("=== Company ===")
	c.ListEmployees()
}
