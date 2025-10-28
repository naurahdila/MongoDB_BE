package service

import (
	"alumni/app/models"
	"alumni/app/repository"
	"alumni/database"
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

// Buat instance repository MongoDB
var alumniRepo = repository.NewAlumniRepository(database.MongoDB)

// ===================================================
// GET ALL ALUMNI
// ===================================================
func GetAllAlumni(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	alumni, err := alumniRepo.GetAll(ctx)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "Gagal mengambil data alumni: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    alumni,
	})
}

// ===================================================
// GET ALUMNI BY ID
// ===================================================
func GetAlumniByID(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	id := c.Params("id")
	alumni, err := alumniRepo.GetByID(ctx, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"error":   fmt.Sprintf("Alumni tidak ditemukan: %v", err),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    alumni,
	})
}

// ===================================================
// JUMLAH ALUMNI BY TAHUN LULUS
// ===================================================
func Jumlah(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tahun := 2027
	count, err := alumniRepo.CountByTahunLulus(ctx, tahun)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "Gagal menghitung jumlah alumni: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"jumlah":  count,
	})
}

// ===================================================
// CREATE ALUMNI
// ===================================================
func CreateAlumni(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var req models.CreateAlumniRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Format request tidak valid",
		})
	}

	id, err := alumniRepo.Create(ctx, req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "Gagal menambahkan alumni: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"id":      id,
	})
}

// ===================================================
// UPDATE ALUMNI
// ===================================================
func UpdateAlumni(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	id := c.Params("id")
	var req models.UpdateAlumniRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Request tidak valid",
		})
	}

	if err := alumniRepo.Update(ctx, id, req); err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"error":   "Gagal update alumni: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
	})
}

// ===================================================
// DELETE ALUMNI
// ===================================================
func DeleteAlumni(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	id := c.Params("id")
	if err := alumniRepo.Delete(ctx, id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "Gagal menghapus alumni: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
	})
}

// ===================================================
// GET ALUMNI BY GAJI RANGE
// ===================================================
func GetAlumniByGajiRange(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	min, err := strconv.Atoi(c.Query("min"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Parameter 'min' harus angka",
		})
	}

	max, err := strconv.Atoi(c.Query("max"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Parameter 'max' harus angka",
		})
	}

	alumni, err := alumniRepo.GetByGajiRange(ctx, min, max)
	if err != nil {
		log.Println("[ERROR] GetAlumniByGajiRange:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Gagal mengambil data: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    alumni,
	})
}

// ===================================================
// GET ALUMNI PAGINATION
// ===================================================
func GetAlumniPagination(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	sortBy := c.Query("sortBy", "nama")
	order := c.Query("order", "asc")
	search := c.Query("search", "")

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	skip := int64((page - 1) * limit)
	alumni, err := alumniRepo.GetPaginated(ctx, search, sortBy, order, int64(limit), skip)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	total, _ := alumniRepo.CountSearch(ctx, search)
	pages := int((total + int64(limit) - 1) / int64(limit))

	response := models.AlumniResponse{
		Data: alumni,
		Meta: models.MetaInfo{
			Page:   page,
			Limit:  limit,
			Total:  int(total),
			Pages:  pages,
			SortBy: sortBy,
			Order:  strings.ToLower(order),
			Search: search,
		},
	}

	return c.JSON(response)
}

// ===================================================
// GET ALUMNI DENGAN 2 PEKERJAAN
// ===================================================
func GetTwoJobs(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	alumni, err := alumniRepo.GetTwoJobs(ctx)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Gagal mengambil data: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    alumni,
	})
}
