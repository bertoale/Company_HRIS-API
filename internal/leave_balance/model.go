package leave_balance

import (
	"company_iam/internal/employee"
	"company_iam/internal/leave_type"
)

type LeaveBalance struct {
	ID          uint `gorm:"primaryKey"`
	EmployeeID  uint `gorm:"not null;index"`
	LeaveTypeID uint `gorm:"not null;index"`
	Year        int  `gorm:"not null;index"`
	Balance     int  `gorm:"not null"`

	Employee  employee.Employee `gorm:"foreignKey:EmployeeID"`
	LeaveType leave_type.LeaveType         `gorm:"foreignKey:LeaveTypeID"`
}