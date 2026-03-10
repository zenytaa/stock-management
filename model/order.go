package model

import "time"

type Order struct {
	ID         uint `gorm:"primaryKey"`
	ItemID     uint
	Item       Item `gorm:"foreignKey:ItemID"`
	LocationID uint
	Location   Location `gorm:"foreignKey:LocationID"`
	Quantity   int
	Status     string
	OrderDate  time.Time
}
