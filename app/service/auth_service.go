package service

import (
	"alumni/app/models"
	"alumni/app/repository"
	"context"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var jwtSecret = []byte("supersecretkey")
type AuthService struct {
	Repo *AuthRepository
}

func NewAuthService(repo *repository.UserRepository) *AuthService {
	return &AuthService{UserRepo: repo}
}
func (s *AuthService) Register(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var req models.User
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Data tidak valid"})
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Gagal mengenkripsi password"})
	}
	req.Password = string(hashedPassword)

	// Simpan ke MongoDB
	id, err := s.UserRepo.CreateUser(ctx, &req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Gagal mendaftarkan user"})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"message": "Registrasi berhasil",
		"user_id": id,
	})
}

func (s *AuthService) Login(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var req models.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Data login tidak valid"})
	}

	// Cek user
	user, err := s.UserRepo.GetUserByUsername(ctx, req.Username)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Kesalahan server"})
	}
	if user == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "User tidak ditemukan"})
	}

	// Cek password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Password salah"})
	}

	// Generate JWT token
	claims := models.JWTClaims{
		UserID:   user.ID,
		Username: user.Username,
		Role:     user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(72 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString(jwtSecret)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Gagal membuat token"})
	}

	res := models.LoginResponse{
		User:  *user,
		Token: signedToken,
	}

	return c.JSON(res)
}

// Constructor untuk inisialisasi service
func NewAlumniService(repo *repository.AlumniRepository) *AlumniService {
	return &AlumniService{Repo: repo}
}

// ========================== CRUD ===============================

func (s *AlumniService) GetAllAlumni(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	data, err := s.Repo.GetAll(ctx)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"success": false, "error": "Gagal mengambil data"})
	}
	return c.JSON(fiber.Map{"success": true, "data": data})
}

func (s *AlumniService) GetAlumniByID(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	id := c.Params("id")
	data, err := s.Repo.GetByID(ctx, id)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"success": false, "error": "Alumni tidak ditemukan"})
	}
	return c.JSON(fiber.Map{"success": true, "data": data})
}

func (s *AlumniService) CreateAlumni(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var req models.CreateAlumniRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"success": false, "error": "Request tidak valid"})
	}

	id, err := s.Repo.Create(ctx, req)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"success": false, "error": "Gagal menambahkan alumni"})
	}

	return c.Status(201).JSON(fiber.Map{"success": true, "id": id})
}

func (s *AlumniService) UpdateAlumni(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	id := c.Params("id")
	var req models.UpdateAlumniRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Request tidak valid"})
	}

	if err := s.Repo.Update(ctx, id, req); err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Alumni tidak ditemukan"})
	}

	return c.JSON(fiber.Map{"success": true})
}

func (s *AlumniService) DeleteAlumni(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	id := c.Params("id")
	if err := s.Repo.Delete(ctx, id); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal menghapus data"})
	}
	return c.JSON(fiber.Map{"success": true})
}

// ========================== QUERY TAMBAHAN ===============================

func (s *AlumniService) Jumlah(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	count, err := s.Repo.CountByTahunLulus(ctx, 2027)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal menghitung jumlah alumni"})
	}
	return c.JSON(fiber.Map{"success": true, "jumlah": count})
}

func (s *AlumniService) GetAlumniByGajiRange(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	min, err := strconv.Atoi(c.Query("min"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Parameter 'min' harus angka"})
	}
	max, err := strconv.Atoi(c.Query("max"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Parameter 'max' harus angka"})
	}

	data, err := s.Repo.GetByGajiRange(ctx, min, max)
	if err != nil {
		log.Printf("[ERROR] GetAlumniByGajiRange: %v", err)
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "data": data})
}

func (s *AlumniService) GetAlumniPagination(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	page, _ := strconv.Atoi(c.Query("page", "1"))
	limitStr := c.Query("limit", "10")
	sortBy := c.Query("sortBy", "nama")
	order := c.Query("order", "asc")
	search := c.Query("search", "")

	limit, _ := strconv.ParseInt(limitStr, 10, 64)
	if limit <= 0 {
		limit = 10
	}
	skip := int64((page - 1) * int(limit))

	allowedSort := map[string]bool{
		"nama":            true,
		"tahun_lulus":     true,
		"posisi_jabatan":  true,
		"bidang_industri": true,
	}

	if !allowedSort[sortBy] {
		sortBy = "nama"
	}

	if strings.ToLower(order) != "desc" {
		order = "asc"
	}

	data, err := s.Repo.GetPaginated(ctx, search, sortBy, order, limit, skip)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	total, err := s.Repo.CountSearch(ctx, search)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	pages := int((total + limit - 1) / limit)

	response := models.AlumniResponse{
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

func (s *AlumniService) GetTwoJobs(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	data, err := s.Repo.GetTwoJobs(ctx)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "data": data})
}
