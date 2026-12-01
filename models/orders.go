package models

import "time"

type Orders struct {
	User_id     uint `json:"user_id"`
	Total_item  int `json:"total_item"`
	Total_harga int `json:"total_harga"`
	Status      bool `json:"status"`
	Tanggal     time.Time `json:"tanggal"`
}