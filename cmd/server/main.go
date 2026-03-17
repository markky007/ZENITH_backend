package main

import (
	"fmt"
	"github.com/joho/godotenv"
	"github.com/yourname/backend/internal/database"
	"github.com/yourname/backend/internal/router"
	"log"
	"net/http"
	"os"
)

func main() {
	// 1. โหลดไฟล์ .env (ปรับ Path ตามจริง ถ้า main.go อยู่ลึกให้ใส่ ../../.env)
	err := godotenv.Load(".env")
	if err != nil {
		log.Println("แจ้งเตือน: ไม่พบไฟล์ .env จะใช้ค่าจาก Environment Variables ของระบบแทน")
	}
	// 3. เชื่อมต่อฐานข้อมูล
	database.ConnectDB()
	database.AutoMigrate()

	// 4. ติดตั้ง HTTP Router
	r := router.NewRouter()

	// 5. เริ่ม Server
	portEnv := os.Getenv("PORT")
	if portEnv == "" {
		portEnv = "8080"
	}
	addr := fmt.Sprintf(":%s", portEnv)

	fmt.Println("--- ยินดีด้วย! ---")
	fmt.Printf("ZENITH Project Backend is running on port %s 🎉\n", portEnv)
	log.Fatal(http.ListenAndServe(addr, r))
}
