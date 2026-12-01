package models

import "gorm.io/gorm"

type Products struct {
	gorm.Model
	Nama   string `gorm:"type:varchar(30)" json:"nama"`
	Harga  int32    `json:"harga"`
	Jumlah int32    `json:"jumlah"`

	OrderDetails []Order_detail `gorm:"foreignKey:Product_id" json:"-"`
}