package employee

import (
	"time"
)

type GenderEnum string

const (
	GenderMale   GenderEnum = "male"
	GenderFemale GenderEnum = "female"
)

type EmploymentStatusEnum string

const (
	EmploymentStatusProbation EmploymentStatusEnum = "probation"
	EmploymentStatusPermanent EmploymentStatusEnum = "permanent"
	EmploymentStatusContract  EmploymentStatusEnum = "contract"
	EmploymentStatusResigned  EmploymentStatusEnum = "resigned"
)

type MaritalStatusEnum string

const (
	MaritalStatusSingle   MaritalStatusEnum = "single"
	MaritalStatusMarried  MaritalStatusEnum = "married"
	MaritalStatusDivorced MaritalStatusEnum = "divorced"
	MaritalStatusWidowed  MaritalStatusEnum = "widowed"
)

type Employee struct {
	ID               uint       `gorm:"primaryKey"`
	EmployeeNumber   int        `gorm:"unique"`
	UserID           uint       `gorm:"unique"`
	Name             string     `gorm:"not null"`
	Gender           GenderEnum `gorm:""`
	BirthDate        time.Time
	Phone            string
	EmailPersonal    string
	MaritalStatus    MaritalStatusEnum
	EmploymentStatus EmploymentStatusEnum
	JoinDate         time.Time
	ResignDate       *time.Time
	CreatedAt        time.Time `gorm:"autoCreateTime"`
	UpdatedAt        time.Time `gorm:"autoUpdateTime"`
}


// dto.go
type UserDTO struct {
    ID     uint   `json:"id"`
    Email  string `json:"email"`
    Status string `json:"status"`
}

type EmployeeResponse struct {
    ID               uint                 `json:"id"`
    EmployeeNumber   int                  `json:"employeeNumber"`
    Name             string               `json:"name"`
    EmploymentStatus EmploymentStatusEnum `json:"employmentStatus"`
    JoinDate         time.Time            `json:"joinDate"`
    User             UserDTO              `json:"user"`
}