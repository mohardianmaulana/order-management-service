package models

import "gorm.io/gorm"

type Users struct {
	gorm.Model
	Nama string `gorm:"type:varchar(30)" json:"nama"`
	Orders []Orders `gorm:"foreignKey:User_id" json:"orders"`
}