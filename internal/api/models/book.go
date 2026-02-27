package models

type Book struct {
	BaseModel
	Title  string `gorm:"type:varchar(255);not null"`
	Author string `gorm:"type:varchar(255);not null"`
	Year   int    `gorm:"not null"`
}
