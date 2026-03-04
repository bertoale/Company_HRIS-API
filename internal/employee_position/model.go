package employee_positionS

import (
	"company_iam/internal/department"
	"company_iam/internal/employee"
	"company_iam/internal/position"
	"time"
)

type EmployeePosition struct {
	ID           uint       `gorm:"primaryKey"`
	EmployeeID   uint       `gorm:"not null;index"`
	DepartmentID uint       `gorm:"not null;index"`
	PositionID   uint       `gorm:"not null;index"`
	StartDate    time.Time  `gorm:"not null"`
	EndDate      *time.Time // nullable
	IsActive     bool       `gorm:"not null;default:true"`

	Employee   employee.Employee   `gorm:"foreignKey:EmployeeID"`
	Department department.Department `gorm:"foreignKey:DepartmentID"`
	Position   position.Position   `gorm:"foreignKey:PositionID"`
}