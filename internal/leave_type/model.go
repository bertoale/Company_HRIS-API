package leave_type

type LeaveTypeNameEnum string

const (
	LeaveTypeAnnual LeaveTypeNameEnum = "annual"
	LeaveTypeSick   LeaveTypeNameEnum = "sick"
	LeaveTypeUnpaid LeaveTypeNameEnum = "unpaid"
)

type LeaveType struct {
	ID          uint              `gorm:"primaryKey"`
	Name        LeaveTypeNameEnum `gorm:"type:varchar(20);unique;not null"`
	AnnualQuota int               `gorm:"not null"` // jatah per tahun
}