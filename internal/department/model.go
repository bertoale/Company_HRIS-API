package department

type Department struct {
	ID       uint  `gorm:""`
	Name     string     `gorm:"not null"`
	ParentID uint `gorm:"type:uuid"` // nullable, self reference

	Parent   *Department  `gorm:"foreignKey:ParentID"`
	Children []Department `gorm:"foreignKey:ParentID"`
}