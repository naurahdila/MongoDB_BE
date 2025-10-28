package service

import (
	"alumni/app/models"
	"alumni/app/repository"
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

type PekerjaanService struct {
	Repo *repository.PekerjaanRepository
}

// Constructor
func NewPekerjaanService(repo *repository.PekerjaanRepository) *PekerjaanService {
	return &PekerjaanService{Repo: repo}
}

// ------------------ CRUD ----------------------------------

func (s *PekerjaanService) GetAllPekerjaan(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	data, err := s.Repo.GetAllPekerjaan(ctx)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal mengambil data"})
	}
	return c.JSON(data)
}

func (s *PekerjaanService) GetPekerjaanByID(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	id := c.Params("id")
	data, err := s.Repo.GetPekerjaanByID(ctx, id)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Pekerjaan tidak ditemukan"})
	}
	return c.JSON(data)
}

func (s *PekerjaanService) GetPekerjaanByAlumniID(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	alumniID := c.Params("alumni_id")
	data, err := s.Repo.GetPekerjaanByAlumniID(ctx, alumniID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal mengambil data"})
	}
	return c.JSON(data)
}

func (s *PekerjaanService) CreatePekerjaan(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var req models.CreatePekerjaanRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Request tidak valid"})
	}

	data, err := s.Repo.CreatePekerjaan(ctx, req)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal menambahkan pekerjaan"})
	}
	return c.Status(201).JSON(fiber.Map{
		"success": true,
		"data":    data,
	})
}

func (s *PekerjaanService) UpdatePekerjaan(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	id := c.Params("id")

	var req models.CreatePekerjaanRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Request tidak valid"})
	}

	err := s.Repo.UpdatePekerjaan(ctx, id, req)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal memperbarui data"})
	}

	return c.JSON(fiber.Map{"success": true})
}

func (s *PekerjaanService) DeletePekerjaan(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	id := c.Params("id")
	err := s.Repo.DeletePekerjaan(ctx, id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal menghapus data"})
	}
	return c.JSON(fiber.Map{"success": true})
}

// ------------------ PAGINATION -----------------------------

func (s *PekerjaanService) GetPekerjaanPagination(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	page, _ := strconv.Atoi(c.Query("page", "1"))
	limitStr := c.Query("limit", "10")
	sortBy := c.Query("sortBy", "created_at")
	order := c.Query("order", "asc")
	search := c.Query("search", "")

	limit, _ := strconv.ParseInt(limitStr, 10, 64)
	if limit <= 0 {
		limit = 10
	}
	offset := int64((page - 1) * int(limit))

	allowedSort := map[string]bool{
		"nama_perusahaan": true,
		"posisi_jabatan":  true,
		"bidang_industri": true,
		"lokasi_kerja":    true,
		"created_at":      true,
	}
	if !allowedSort[sortBy] {
		sortBy = "created_at"
	}

	if strings.ToLower(order) != "desc" {
		order = "asc"
	}

	data, err := s.Repo.GetPekerjaanRepo(ctx, search, sortBy, order, limit, offset)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	total, _ := s.Repo.CountPekerjaanRepo(ctx, search)
	pages := int((total + limit - 1) / limit)

	response := models.PekerjaanResponse{
		Data: data,
		Meta: models.MetaInfo{
			Page:   page,
			Limit:  int(limit),
			Total:  int(total),
			Pages:  pages,
			SortBy: sortBy,
			Order:  order,
			Search: search,
		},
	}
	return c.JSON(response)
}

// ------------------ SOFT DELETE -----------------------------

func (s *PekerjaanService) SoftDeletePekerjaanUser(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	id := c.Params("id")

	userIDVal := c.Locals("user_id")
	roleVal := c.Locals("role")

	if userIDVal == nil || roleVal == nil {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
	}

	userID := fmt.Sprintf("%v", userIDVal)
	role := fmt.Sprintf("%v", roleVal)

	var err error
	if role == "admin" {
		err = s.Repo.SoftDeleteByAdmin(ctx, id, userID)
	} else {
		err = s.Repo.SoftDeleteByUser(ctx, id, userID)
	}

	if err != nil {
		return c.Status(403).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "Soft delete berhasil"})
}

// ------------------ HARD DELETE -----------------------------

func (s *PekerjaanService) HardDeletePekerjaan(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	id := c.Params("id")
	userIDVal := c.Locals("user_id")
	roleVal := c.Locals("role")

	if userIDVal == nil || roleVal == nil {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
	}

	userID := fmt.Sprintf("%v", userIDVal)
	role := fmt.Sprintf("%v", roleVal)

	var err error
	if role == "admin" {
		err = s.Repo.HardDeleteByAdmin(ctx, id)
	} else {
		err = s.Repo.HardDeleteByUser(ctx, id, userID)
	}

	if err != nil {
		return c.Status(403).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "Hard delete berhasil"})
}

// ------------------ GET DELETED -----------------------------

func (s *PekerjaanService) GetDeletePekerjaan(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	role := fmt.Sprintf("%v", c.Locals("role"))
	userID := fmt.Sprintf("%v", c.Locals("user_id"))

	var data []models.Pekerjaan
	var err error

	if role == "admin" {
		data, err = s.Repo.GetDeletePekerjaanAdmin(ctx)
	} else {
		data, err = s.Repo.GetDeletePekerjaanUser(ctx, userID)
	}

	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "data": data})
}

// ------------------ RESTORE -----------------------------

func (s *PekerjaanService) RestorePekerjaanUser(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	id := c.Params("id")
	role := fmt.Sprintf("%v", c.Locals("role"))
	userID := fmt.Sprintf("%v", c.Locals("user_id"))

	var err error
	if role == "admin" {
		err = s.Repo.RestoreByAdmin(ctx, id)
	} else {
		err = s.Repo.RestoreByUser(ctx, id, userID)
	}

	if err != nil {
		return c.Status(403).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "Pekerjaan berhasil direstore"})
}
