package model

type Location struct {
	ID   uint `gorm:"primaryKey"`
	Name string
}
