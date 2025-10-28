package route

import (
	"alumni/app/repository"
	"alumni/app/service"
	"alumni/database"
	"alumni/middleware"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {
	app.Use(middleware.Logger())

	alumniRepo := repository.NewAlumniRepository(database.MongoDB)
	alumniService := service.NewAlumniService(alumniRepo)

	pekerjaanRepo := repository.NewPekerjaanRepository(database.MongoDB)
	pekerjaanService := service.NewPekerjaanService(pekerjaanRepo)

	userRepo := repository.NewUserRepository()
	Service := service.NewAuthService(userRepo)

	auth := app.Group("/auth")
	auth.Post("/login", Service.Login)
	auth.Post("/register", service.Register)

	alumni := app.Group("/alumni", middleware.AuthMiddleware())

	alumni.Get("/", alumniService.GetAllAlumni)
	alumni.Get("/jumlah", alumniService.Jumlah)
	alumni.Get("/:id", alumniService.GetAlumniByID)

	alumni.Post("/", middleware.AdminOnly(), alumniService.CreateAlumni)
	alumni.Put("/:id", middleware.AdminOnly(), alumniService.UpdateAlumni)
	alumni.Delete("/:id", middleware.AdminOnly(), alumniService.DeleteAlumni)

	pekerjaan := app.Group("/pekerjaan", middleware.AuthMiddleware())

	pekerjaan.Get("/", pekerjaanService.GetAllPekerjaan)
	pekerjaan.Get("/trash", pekerjaanService.GetDeletePekerjaan)
	pekerjaan.Get("/:id", pekerjaanService.GetPekerjaanByID)
	pekerjaan.Get("/alumni/:alumni_id", pekerjaanService.GetPekerjaanByAlumniID)

	pekerjaan.Post("/", middleware.AdminOnly(), pekerjaanService.CreatePekerjaan)
	pekerjaan.Put("/:id", middleware.AdminOnly(), pekerjaanService.UpdatePekerjaan)
	pekerjaan.Delete("/:id", middleware.AdminOnly(), pekerjaanService.DeletePekerjaan)

	pekerjaan.Delete("/:id/soft", pekerjaanService.SoftDeletePekerjaanUser)
	pekerjaan.Put("/:id/restore", pekerjaanService.RestorePekerjaanUser)
	pekerjaan.Delete("/:id/hard", pekerjaanService.HardDeletePekerjaan)

	// =======================
	// Report routes
	// =======================
	report := app.Group("/report", middleware.AuthMiddleware())
	report.Get("/alumni-by-gaji", alumniService.GetAlumniByGajiRange)
	report.Get("/alumni", alumniService.GetAlumniPagination)
	report.Get("/pekerjaan", pekerjaanService.GetPekerjaanPagination)
	report.Get("/alumnitwojobs", alumniService.GetTwoJobs)
}
