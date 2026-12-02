# Order Management Service

REST API untuk mengelola produk dan pesanan menggunakan Golang.

## Tech Stack

- Golang
- GORM
- MySQL
- REST API

## Architecture

Project ini menggunakan Controller-Service-Repository Pattern.

## Features

- List User
- Create User
- Product Management
- Create Order
- Get Orders
- Cancel Order
- Stock Management

## Installation

1. Clone repository.
2. Install dependencies:

   go mod tidy

3. Konfigurasi database pada file .env.
4. Pastikan MySQL telah berjalan
5. Jalankan aplikasi:

   go run main.go