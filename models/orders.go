package models

import (
	"time"

	"gorm.io/gorm"
)

type Orders struct {
	gorm.Model
	User_id     uint `json:"user_id"`
	Total_item  int32 `json:"total_item"`
	Total_harga int32 `json:"total_harga"`
	Status      string `gorm:"type:varchar(20)" json:"status"`
	Tanggal     time.Time `json:"tanggal"`

	User Users `gorm:"foreignKey:User_id;references:ID" json:"user"`
	OrderDetails []Order_detail `gorm:"foreignKey:Order_id" json:"order_details"`
}