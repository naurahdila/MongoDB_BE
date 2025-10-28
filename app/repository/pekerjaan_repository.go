package repository

import (
	"alumni/app/models"
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type PekerjaanRepository struct {
	Collection *mongo.Collection
}

func NewPekerjaanRepository(db *mongo.Database) *PekerjaanRepository {
	return &PekerjaanRepository{
		Collection: db.Collection("pekerjaan_alumni"),
	}
}


func (r *PekerjaanRepository) GetAllPekerjaan(ctx context.Context) ([]models.Pekerjaan, error) {
	cursor, err := r.Collection.Find(ctx, bson.M{"is_delete": false})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var result []models.Pekerjaan
	if err := cursor.All(ctx, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func (r *PekerjaanRepository) GetPekerjaanByID(ctx context.Context, id string) (*models.Pekerjaan, error) {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, errors.New("invalid id format")
	}
	var p models.Pekerjaan
	err = r.Collection.FindOne(ctx, bson.M{"_id": objID, "is_delete": false}).Decode(&p)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	return &p, err
}

func (r *PekerjaanRepository) GetPekerjaanByAlumniID(ctx context.Context, alumniID string) ([]models.Pekerjaan, error) {
	alumniObj, err := primitive.ObjectIDFromHex(alumniID)
	if err != nil {
		return nil, errors.New("invalid alumni id")
	}

	cursor, err := r.Collection.Find(ctx, bson.M{"alumni_id": alumniObj, "is_delete": false})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var result []models.Pekerjaan
	if err := cursor.All(ctx, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func (r *PekerjaanRepository) CreatePekerjaan(ctx context.Context, req models.CreatePekerjaanRequest) (*models.Pekerjaan, error) {
	alumniObj, err := primitive.ObjectIDFromHex(req.AlumniID)
	if err != nil {
		return nil, errors.New("invalid alumni id")
	}

	newData := models.Pekerjaan{
		ID:              primitive.NewObjectID(),
		AlumniID:        alumniObj,
		NamaPerusahaan:  req.NamaPerusahaan,
		Posisi:          req.Posisi,
		BidangIndustri:  req.BidangIndustri,
		LokasiKerja:     req.LokasiKerja,
		GajiRange:       req.GajiRange,
		GajiMin:         req.GajiMin,
		GajiMax:         req.GajiMax,
		TanggalMulai:    req.TanggalMulai,
		TanggalSelesai:  req.TanggalSelesai,
		StatusPekerjaan: req.StatusPekerjaan,
		Deskripsi:       req.Deskripsi,
		IsDelete:        false,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	_, err = r.Collection.InsertOne(ctx, newData)
	if err != nil {
		return nil, err
	}
	return &newData, nil
}

func (r *PekerjaanRepository) UpdatePekerjaan(ctx context.Context, id string, req models.CreatePekerjaanRequest) error {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return errors.New("invalid id format")
	}

	update := bson.M{
		"$set": bson.M{
			"nama_perusahaan":  req.NamaPerusahaan,
			"posisi_jabatan":   req.Posisi,
			"bidang_industri":  req.BidangIndustri,
			"lokasi_kerja":     req.LokasiKerja,
			"gaji_range":       req.GajiRange,
			"gaji_min":         req.GajiMin,
			"gaji_max":         req.GajiMax,
			"tanggal_mulai":    req.TanggalMulai,
			"tanggal_selesai":  req.TanggalSelesai,
			"status_pekerjaan": req.StatusPekerjaan,
			"deskripsi":        req.Deskripsi,
			"updated_at":       time.Now(),
		},
	}

	_, err = r.Collection.UpdateByID(ctx, objID, update)
	return err
}

// DeletePekerjaan (hapus permanen)
func (r *PekerjaanRepository) DeletePekerjaan(ctx context.Context, id string) error {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return errors.New("invalid id format")
	}
	_, err = r.Collection.DeleteOne(ctx, bson.M{"_id": objID})
	return err
}

// ------------------- SEARCH & PAGINATION ------------------------

func (r *PekerjaanRepository) GetPekerjaanRepo(ctx context.Context, search, sortBy, order string, limit, offset int64) ([]models.Pekerjaan, error) {
	filter := bson.M{
		"$and": []bson.M{
			{"is_delete": false},
			{
				"$or": []bson.M{
					{"nama_perusahaan": bson.M{"$regex": search, "$options": "i"}},
					{"posisi_jabatan": bson.M{"$regex": search, "$options": "i"}},
					{"bidang_industri": bson.M{"$regex": search, "$options": "i"}},
				},
			},
		},
	}

	sortDir := 1
	if order == "desc" {
		sortDir = -1
	}

	opts := options.Find().
		SetSort(bson.D{{Key: sortBy, Value: sortDir}}).
		SetLimit(limit).
		SetSkip(offset)

	cursor, err := r.Collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var result []models.Pekerjaan
	if err := cursor.All(ctx, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func (r *PekerjaanRepository) CountPekerjaanRepo(ctx context.Context, search string) (int64, error) {
	filter := bson.M{
		"$or": []bson.M{
			{"nama_perusahaan": bson.M{"$regex": search, "$options": "i"}},
			{"posisi_jabatan": bson.M{"$regex": search, "$options": "i"}},
			{"bidang_industri": bson.M{"$regex": search, "$options": "i"}},
		},
	}
	return r.Collection.CountDocuments(ctx, filter)
}

// ------------------------ SOFT DELETE ---------------------------

// SoftDeleteByAdmin
func (r *PekerjaanRepository) SoftDeleteByAdmin(ctx context.Context, pekerjaanID, admin string) error {
	objID, err := primitive.ObjectIDFromHex(pekerjaanID)
	if err != nil {
		return errors.New("invalid pekerjaan id")
	}
	now := time.Now()
	update := bson.M{
		"$set": bson.M{
			"is_delete":  true,
			"deleted_at": now,
			"deleted_by": admin,
		},
	}
	_, err = r.Collection.UpdateByID(ctx, objID, update)
	return err
}

// SoftDeleteByUser
func (r *PekerjaanRepository) SoftDeleteByUser(ctx context.Context, pekerjaanID, user string) error {
	objID, err := primitive.ObjectIDFromHex(pekerjaanID)
	if err != nil {
		return err
	}
	now := time.Now()
	update := bson.M{
		"$set": bson.M{
			"is_delete":  true,
			"deleted_at": now,
			"deleted_by": user,
		},
	}
	_, err = r.Collection.UpdateOne(ctx, bson.M{"_id": objID, "deleted_by": bson.M{"$ne": user}}, update)
	return err
}

// ------------------------ HARD DELETE ---------------------------

func (r *PekerjaanRepository) HardDeleteByAdmin(ctx context.Context, pekerjaanID string) error {
	objID, err := primitive.ObjectIDFromHex(pekerjaanID)
	if err != nil {
		return err
	}
	_, err = r.Collection.DeleteOne(ctx, bson.M{"_id": objID})
	return err
}

func (r *PekerjaanRepository) HardDeleteByUser(ctx context.Context, pekerjaanID, user string) error {
	objID, err := primitive.ObjectIDFromHex(pekerjaanID)
	if err != nil {
		return err
	}
	_, err = r.Collection.DeleteOne(ctx, bson.M{"_id": objID, "deleted_by": user})
	return err
}

// ----------------------- VIEW DELETED ----------------------------

func (r *PekerjaanRepository) GetDeletePekerjaanAdmin(ctx context.Context) ([]models.Pekerjaan, error) {
	cursor, err := r.Collection.Find(ctx, bson.M{"is_delete": true}, options.Find().SetSort(bson.D{{Key: "deleted_at", Value: -1}}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var result []models.Pekerjaan
	if err := cursor.All(ctx, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func (r *PekerjaanRepository) GetDeletePekerjaanUser(ctx context.Context, user string) ([]models.Pekerjaan, error) {
	cursor, err := r.Collection.Find(ctx, bson.M{"is_delete": true, "deleted_by": user})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var result []models.Pekerjaan
	if err := cursor.All(ctx, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ------------------------ RESTORE -------------------------------

func (r *PekerjaanRepository) RestoreByAdmin(ctx context.Context, pekerjaanID string) error {
	objID, err := primitive.ObjectIDFromHex(pekerjaanID)
	if err != nil {
		return err
	}
	update := bson.M{
		"$set": bson.M{
			"is_delete":  false,
			"deleted_at": nil,
			"deleted_by": nil,
		},
	}
	_, err = r.Collection.UpdateByID(ctx, objID, update)
	return err
}

func (r *PekerjaanRepository) RestoreByUser(ctx context.Context, pekerjaanID, user string) error {
	objID, err := primitive.ObjectIDFromHex(pekerjaanID)
	if err != nil {
		return err
	}
	update := bson.M{
		"$set": bson.M{
			"is_delete":  false,
			"deleted_at": nil,
			"deleted_by": nil,
		},
	}
	_, err = r.Collection.UpdateOne(ctx, bson.M{"_id": objID, "deleted_by": user}, update)
	return err
}
