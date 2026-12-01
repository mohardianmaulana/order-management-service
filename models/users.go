package models

import "gorm.io/gorm"

type Users struct {
	gorm.Model
	Nama string `json:"nama"`
}