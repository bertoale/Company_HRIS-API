package attendance

import (
	"company_iam/internal/employee"
	"time"
)

type AttendanceStatusEnum string

const (
	AttendanceStatusPresent AttendanceStatusEnum = "present"
	AttendanceStatusAbsent  AttendanceStatusEnum = "absent"
	AttendanceStatusLeave   AttendanceStatusEnum = "leave"
	AttendanceStatusSick    AttendanceStatusEnum = "sick"
)

type Attendance struct {
	ID         uint                 `gorm:"primaryKey"`
	EmployeeID uint                 `gorm:"not null;index"`
	Date       time.Time            `gorm:"not null;index"` // tanggal absensi
	CheckIn    *time.Time           // nullable (belum check in)
	CheckOut   *time.Time           // nullable
	Status     AttendanceStatusEnum `gorm:"type:varchar(20);not null"`
	Employee employee.Employee `gorm:"foreignKey:EmployeeID"`
}

type AttendanceResponse struct{
	ID uint `json:"id"`
	EmployeeID uint `json:"employee_id"`
}