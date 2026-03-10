package model

type Inventory struct {
	ID         uint `gorm:"primaryKey"`
	ItemID     uint
	Item       Item `gorm:"foreignKey:ItemID"`
	LocationID uint
	Location   Location `gorm:"foreignKey:LocationID"`
	Quantity   int
}
