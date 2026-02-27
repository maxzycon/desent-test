package models

import "gorm.io/gorm"

type BaseModel struct {
	gorm.Model
	UUID string `gorm:"type:char(36);default:(UUID())"`
}
