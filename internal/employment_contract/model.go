package employment_contract

import (
	"company_iam/internal/employee"
	"time"
)

type ContractTypeEnum string

const (
	ContractTypePermanent ContractTypeEnum = "permanent"
	ContractTypeContract  ContractTypeEnum = "contract"
)

type EmploymentContract struct {
	ID           uint             `gorm:"primaryKey"`
	EmployeeID   uint             `gorm:"not null;index"`
	ContractType ContractTypeEnum `gorm:"type:varchar(20);not null"`
	StartDate    time.Time        `gorm:"not null"`
	EndDate      time.Time        `gorm:"not null"`
	SalaryBasic  *float64         `gorm:"type:decimal(15,2)"` // nullable
	IsActive     bool             `gorm:"not null;default:true"`

	Employee employee.Employee `gorm:"foreignKey:EmployeeID"`
}