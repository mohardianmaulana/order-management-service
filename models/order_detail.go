package models

import "gorm.io/gorm"

type Order_detail struct {
	gorm.Model
	Product_id       uint `json:"product_id"`
	Order_id         uint `json:"order_id"`
	Jumlah           int32  `json:"jumlah"`
	Jumlah_temporary int32  `json:"jumlah_temporary"`
	Harga            int32  `json:"harga"`

	Product Products `gorm:"foreignKey:Product_id;references:ID" json:"product"`
	Order   Orders   `gorm:"foreignKey:Order_id;references:ID" json:"order"`
}