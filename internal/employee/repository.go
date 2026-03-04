// repository.go
package employee

import "gorm.io/gorm"

type Repository interface {
	Create(emp *Employee) error
	GetByID(id uint) (*Employee, error)
	GetAll() ([]Employee, error)
	Update(emp *Employee) error
	Delete(id uint) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db}
}

func (r *repository) Create(emp *Employee) error {
	return r.db.Create(emp).Error
}

func (r *repository) GetByID(id uint) (*Employee, error) {
	var emp Employee
	err := r.db.First(&emp, id).Error
	return &emp, err
}

func (r *repository) GetAll() ([]Employee, error) {
	var employees []Employee
	err := r.db.Find(&employees).Error
	return employees, err
}

func (r *repository) Update(emp *Employee) error {
	return r.db.Save(emp).Error
}

func (r *repository) Delete(id uint) error {
	return r.db.Delete(&Employee{}, id).Error
}