package employee_document

import (
	"company_iam/internal/employee"
	"time"
)

type DocumentTypeEnum string

const (
	DocumentTypeKTP         DocumentTypeEnum = "ktp"
	DocumentTypeContract    DocumentTypeEnum = "contract"
	DocumentTypeCertificate DocumentTypeEnum = "certificate"
)

type EmployeeDocument struct {
	ID            uint             `gorm:"primaryKey"`
	EmployeeID    uint             `gorm:"not null;index"`
	DocumentType  DocumentTypeEnum `gorm:"type:varchar(30);not null"`
	DMSDocumentID string           `gorm:"not null"` // id dari DMS system
	UploadedAt    time.Time        `gorm:"autoCreateTime"`

	Employee employee.Employee `gorm:"foreignKey:EmployeeID"`
}

type 