package model

type StockTransaction struct {
	ID                uint `gorm:"primaryKey"`
	ItemID            uint
	Item              Item `gorm:"foreignKey:ItemID"`
	LocationID        uint
	Location          Location `gorm:"foreignKey:LocationID"`
	TransactionTypeID uint
	TransactionType   TransactionType `gorm:"foreignKey:TransactionTypeID"`
	QuantityChange    int
	Note              string
}
