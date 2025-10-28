package main

import (
	"alumni/config"
	"alumni/database"
	"alumni/route"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func main() {
	// 1️⃣ Load environment variables
	config.LoadEnv()

	// 2️⃣ Load app configuration (PORT, ENV, dll)
	appConfig := config.LoadAppConfig()

	// 3️⃣ Koneksi ke MongoDB
	database.ConnectMongoDB()

	// 4️⃣ Pastikan koneksi tertutup saat server dimatikan
	defer func() {
		if database.MongoDB != nil {
			log.Println("🔌 Menutup koneksi MongoDB...")
		}
	}()

	// 5️⃣ Buat Fiber app
	app := fiber.New(fiber.Config{
		AppName: "Alumni Management System",
	})

	// 6️⃣ Aktifkan CORS
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
	}))

	// 7️⃣ Setup semua route
	route.SetupRoutes(app)

	// 8️⃣ Jalankan server
	log.Printf("🚀 Server berjalan di port %s", appConfig.Port)
	log.Fatal(app.Listen(":" + appConfig.Port))
}
