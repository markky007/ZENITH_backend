package main

import (
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// เปลี่ยนค่าด้านล่างนี้ด้วยข้อมูลจาก Supabase
	dsn := "postgresql://postgres:[Markkung_6724]@db.zcewmgfovheqztqpwxug.supabase.co:5432/postgres"

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	_ = db // Acknowledge db to avoid "declared and not used" error

	if err != nil {
		panic("เชื่อมต่อ Database ไม่สำเร็จ!")
	}

	fmt.Println("เชื่อมต่อ Supabase สำเร็จแล้ว!")

	// ตัวอย่าง: ลองสร้าง Table อัตโนมัติ (AutoMigrate)
	// db.AutoMigrate(&User{}) 
}