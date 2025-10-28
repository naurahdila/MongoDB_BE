package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Pekerjaan struct {
	ID              primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	AlumniID        primitive.ObjectID `bson:"alumni_id" json:"alumni_id"`
	NamaPerusahaan  string             `bson:"nama_perusahaan" json:"nama_perusahaan"`
	Posisi          string             `bson:"posisi_jabatan" json:"posisi_jabatan"`
	BidangIndustri  string             `bson:"bidang_industri,omitempty" json:"bidang_industri,omitempty"`
	LokasiKerja     string             `bson:"lokasi_kerja" json:"lokasi_kerja"`
	GajiRange       string             `bson:"gaji_range,omitempty" json:"gaji_range,omitempty"`
	GajiMin         int64              `bson:"gaji_min,omitempty" json:"gaji_min,omitempty"`
	GajiMax         int64              `bson:"gaji_max,omitempty" json:"gaji_max,omitempty"`
	TanggalMulai    time.Time          `bson:"tanggal_mulai" json:"tanggal_mulai"`
	TanggalSelesai  *time.Time         `bson:"tanggal_selesai,omitempty" json:"tanggal_selesai,omitempty"`
	StatusPekerjaan string             `bson:"status_pekerjaan,omitempty" json:"status_pekerjaan,omitempty"`
	Deskripsi       string             `bson:"deskripsi,omitempty" json:"deskripsi,omitempty"`

	IsDelete  bool       `bson:"is_delete" json:"is_delete"`
	DeletedAt *time.Time `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`
	DeletedBy *string    `bson:"deleted_by,omitempty" json:"deleted_by,omitempty"`
	CreatedAt time.Time  `bson:"created_at,omitempty" json:"created_at,omitempty"`
	UpdatedAt time.Time  `bson:"updated_at,omitempty" json:"updated_at,omitempty"`
}

type CreatePekerjaanRequest struct {
	AlumniID        string     `json:"alumni_id"`
	NamaPerusahaan  string     `json:"nama_perusahaan"`
	Posisi          string     `json:"posisi_jabatan"`
	BidangIndustri  string     `json:"bidang_industri"`
	LokasiKerja     string     `json:"lokasi_kerja"`
	GajiRange       string     `json:"gaji_range"`
	GajiMin         int64      `json:"gaji_min"`
	GajiMax         int64      `json:"gaji_max"`
	TanggalMulai    time.Time  `json:"tanggal_mulai"`
	TanggalSelesai  *time.Time `json:"tanggal_selesai"`
	StatusPekerjaan string     `json:"status_pekerjaan"`
	Deskripsi       string     `json:"deskripsi"`
}

type SoftDeletePekerjaan struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	IsDelete  bool               `bson:"is_delete" json:"is_delete"`
	DeletedBy *string            `bson:"deleted_by,omitempty" json:"deleted_by,omitempty"`
	DeletedAt *time.Time         `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`
}

type HardDeletePekerjaan struct {
	ID primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
}

type RestorePekerjaan struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	IsDelete  bool               `bson:"is_delete" json:"is_delete"`
	DeletedAt *time.Time         `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`
	DeletedBy *string            `bson:"deleted_by,omitempty" json:"deleted_by,omitempty"`
}
