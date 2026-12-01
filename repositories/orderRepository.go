package repositories

import (
	"errors"
	"order-management-service/models"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type OrderRepository struct {
	DB *gorm.DB
}

func NewOrderRepository(db *gorm.DB) *OrderRepository {
	return &OrderRepository{
		DB: db,
	}
}

func (o *OrderRepository) FindAllOrder() ([]models.Orders, error) {
    var orders []models.Orders

    err := o.DB.Preload("User").Find(&orders).Error

    return orders, err
}

func (o *OrderRepository) FindOrderByID(id uint) (*models.Orders, error) {
    var order models.Orders

    err := o.DB.
        Preload("User").
        Preload("OrderDetails").
        Preload("OrderDetails.Product").
        First(&order, id).Error

    if err != nil {
        return nil, err
    }

    return &order, nil
}

func (o *OrderRepository) CreateOrder(order *models.Orders) error {
    return o.DB.Transaction(func(tx *gorm.DB) error {

        var totalItem int32
        var totalHarga int32

        // Mengambil data produk dan menghitung total
        for i := range order.OrderDetails {
            detail := &order.OrderDetails[i]

            var product models.Products

            err := tx.First(&product, detail.Product_id).Error
            if err != nil {
                return err
            }

            // Validasi stok
            if product.Jumlah < detail.Jumlah {
                return errors.New("stok produk tidak mencukupi")
            }

            // Mengambil harga dari database
            detail.Harga = product.Harga

            // Menghitung total
            totalItem += detail.Jumlah
			detail.Jumlah_temporary += detail.Jumlah
            totalHarga += detail.Harga * detail.Jumlah

            // Mengurangi stok produk
            err = tx.Model(&product).
                Update("jumlah", product.Jumlah-detail.Jumlah).Error

            if err != nil {
                return err
            }
        }

        // Mengisi informasi order
        order.Total_item = totalItem
        order.Total_harga = totalHarga
		order.Status = "Diproses"

		loc, _ := time.LoadLocation("Asia/Jakarta")
		order.Tanggal = time.Now().In(loc)

        // Menyimpan order
        err := tx.Omit("OrderDetails").Create(order).Error
		if err != nil {
			return err
		}

        // Menyimpan order detail
        for i := range order.OrderDetails {
            order.OrderDetails[i].Order_id = order.ID

            err := tx.Create(&order.OrderDetails[i]).Error
            if err != nil {
                return err
            }
        }

        return nil
    })
}

func (o *OrderRepository) CancelOrder(id uint) error {
    return o.DB.Transaction(func(tx *gorm.DB) error {

        var order models.Orders

        // Mengambil order beserta detailnya
        // Lock baris order agar pembatalan bersamaan tidak memproses order yang sama.
        err := tx.
            Clauses(clause.Locking{Strength: "UPDATE"}).
            Preload("OrderDetails").
            First(&order, id).Error

        if err != nil {
            return err
        }

        // Mencegah pembatalan lebih dari satu kali
        if order.Status == "Dibatalkan" {
            return errors.New("order sudah dibatalkan")
        }

        // Hanya order yang masih diproses yang bisa dibatalkan
        if order.Status != "Diproses" {
            return errors.New("order tidak dapat dibatalkan")
        }

        // Mengembalikan stok setiap produk
        for i := range order.OrderDetails {
            detail := &order.OrderDetails[i]

            if detail.Jumlah_temporary <= 0 {
                continue
            }

            // Menambahkan kembali stok produk
            result := tx.Model(&models.Products{}).
                Where("id = ?", detail.Product_id).
                UpdateColumn(
                    "jumlah",
                    gorm.Expr("jumlah + ?", detail.Jumlah_temporary),
                )

            if result.Error != nil {
                return result.Error
            }

            if result.RowsAffected == 0 {
                return errors.New("produk tidak ditemukan")
            }

            // Mengosongkan jumlah_temporary agar tidak dikembalikan lagi
            err := tx.Model(detail).
                Update("jumlah_temporary", 0).Error

            if err != nil {
                return err
            }
        }

        // Mengubah status order
        err = tx.Model(&order).
            Update("status", "Dibatalkan").Error

        if err != nil {
            return err
        }

        return nil
    })
}
