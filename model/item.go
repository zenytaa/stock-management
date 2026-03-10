package model

type Item struct {
	ID          uint `gorm:"primaryKey"`
	Name        string
	Unit        string // pouch, pcs
	NetWeight   int
	WeightUnit  string // gram
	BufferStock int
}

func (Item) TableName() string {
	return "items"
}
