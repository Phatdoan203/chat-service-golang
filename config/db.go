package config

import (
	"fmt"
	"log"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func ConnectDB() {
	var err error
	// Lấy thông tin từ biến môi trường (.env)
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_PORT"),
	)

	// Cấu hình GORM Logger (hiển thị SQL trong console khi phát triển)
	newLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags),
		logger.Config{
			SlowThreshold:             time.Second, // Cảnh báo SQL chạy chậm hơn 1s
			LogLevel:                  logger.Info, // Mức độ log
			IgnoreRecordNotFoundError: true,
			Colorful:                  true,
		},
	)

	// Mở kết nối
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: newLogger,
	})

	fmt.Println(os.Getenv("DB_HOST"))
	fmt.Println(os.Getenv("DB_USER"))
	fmt.Println(os.Getenv("DB_PASSWORD"))
	fmt.Println(os.Getenv("DB_NAME"))
	fmt.Println(os.Getenv("DB_PORT"))

	if err != nil {
		log.Fatal("Failed to connect to database: ", err)
	}

	// Cấu hình Connection Pool (Quan trọng cho hiệu suất)
	sqlDB, err := DB.DB()
	if err != nil {
		log.Fatal("Failed to configure connection pool: ", err)
	}

	// SetMaxIdleConns: Số lượng kết nối nhàn rỗi tối đa trong pool
	sqlDB.SetMaxIdleConns(10)
	// SetMaxOpenConns: Số lượng kết nối tối đa được mở đồng thời
	sqlDB.SetMaxOpenConns(100)
	// SetConnMaxLifetime: Thời gian tối đa của một kết nối trước khi bị đóng
	sqlDB.SetConnMaxLifetime(time.Hour)

	fmt.Println("✅ Database connection established")
}
