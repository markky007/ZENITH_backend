package main

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// 1. โหลดไฟล์ .env (ปรับ Path ตามจริง ถ้า main.go อยู่ลึกให้ใส่ ../../.env)
	err := godotenv.Load(".env")
	if err != nil {
		log.Println("แจ้งเตือน: ไม่พบไฟล์ .env จะใช้ค่าจาก Environment Variables ของระบบแทน")
	}

	// 2. ดึงค่าจาก .env มาเก็บในตัวแปร
	user := os.Getenv("DB_USER")
	pass := os.Getenv("DB_PASSWORD")
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	dbName := os.Getenv("DB_NAME")

	// 3. ประกอบ DSN (รูปแบบ Key-Value จะปลอดภัยและไล่ Error ง่ายกว่า)
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=require",
		host, user, pass, dbName, port)

	// 4. เชื่อมต่อฐานข้อมูล
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("การเชื่อมต่อล้มเหลว: %v\n", err)
	}

	// 5. ตรวจสอบการ Ping
	sqlDB, _ := db.DB()
	if err := sqlDB.Ping(); err != nil {
		log.Fatalf("Database ไม่ตอบสนอง: %v\n", err)
	}

	fmt.Println("--- ยินดีด้วย! ---")
	fmt.Println("ZENITH Project เชื่อมต่อผ่าน .env สำเร็จแล้ว! 🎉")
}
