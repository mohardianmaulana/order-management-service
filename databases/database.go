package databases

import (
	"fmt"
	"log"
    "os"

    "github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
    // Membaca file .env
    err := godotenv.Load()
    if err != nil {
        log.Fatal("Gagal membaca file .env:", err)
    }

    dsn := fmt.Sprintf(
        "%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
        os.Getenv("DB_USER"),
        os.Getenv("DB_PASSWORD"),
        os.Getenv("DB_HOST"),
        os.Getenv("DB_PORT"),
        os.Getenv("DB_NAME"),
    )

    database, err := gorm.Open(mysql.Open(dsn), &gorm.Config{}) // membuka koneksi database

    if err != nil {
        log.Fatal("Gagal koneksi database:", err)
    }

    DB = database

    log.Println("Koneksi berhasil")
}