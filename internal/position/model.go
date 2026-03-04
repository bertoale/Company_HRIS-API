package position

type PositionLevelEnum string

const (
	PositionLevelStaff      PositionLevelEnum = "staff"
	PositionLevelSupervisor PositionLevelEnum = "supervisor"
	PositionLevelManager    PositionLevelEnum = "manager"
	PositionLevelDirector   PositionLevelEnum = "director"
)

type Position struct {
	ID    uint              `gorm:"primaryKey"`
	Name  string            `gorm:"not null"`
	Level PositionLevelEnum `gorm:"type:varchar(20);not null"`
}