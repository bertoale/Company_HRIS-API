package leave_request

import (
	"company_iam/internal/employee"
	"company_iam/internal/leave_type"
	"time"
)

type LeaveRequestStatusEnum string

const (
	LeaveStatusPending  LeaveRequestStatusEnum = "pending"
	LeaveStatusApproved LeaveRequestStatusEnum = "approved"
	LeaveStatusRejected LeaveRequestStatusEnum = "rejected"
)

type LeaveRequest struct {
	ID          uint                   `gorm:"primaryKey"`
	EmployeeID  uint                   `gorm:"not null;index"`
	LeaveTypeID uint                   `gorm:"not null;index"`
	StartDate   time.Time              `gorm:"not null"`
	EndDate     time.Time              `gorm:"not null"`
	TotalDays   int                    `gorm:"not null"`
	Status      LeaveRequestStatusEnum `gorm:"type:varchar(20);not null;default:'pending'"`

	ApprovedBy *uint      `gorm:"index"` // nullable (user_id dari IAM)
	ApprovedAt *time.Time // nullable
	CreatedAt  time.Time  `gorm:"autoCreateTime"`

	Employee  employee.Employee  `gorm:"foreignKey:EmployeeID"`
	LeaveType leave_type.LeaveType `gorm:"foreignKey:LeaveTypeID"`
}