package model

type TransactionType struct {
	ID          uint `gorm:"primaryKey"`
	Name        string
	Description *string
}
