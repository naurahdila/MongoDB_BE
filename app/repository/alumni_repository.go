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

type AlumniRepository struct {
	Collection *mongo.Collection
}

// Constructor
func NewAlumniRepository(db *mongo.Database) *AlumniRepository {
	return &AlumniRepository{
		Collection: db.Collection("alumni"),
	}
}

// ===========================================================
// GET ALL
// ===========================================================
func (r *AlumniRepository) GetAll(ctx context.Context) ([]models.Alumni, error) {
	cursor, err := r.Collection.Find(ctx, bson.M{}, options.Find().SetSort(bson.M{"created_at": -1}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var alumni []models.Alumni
	if err = cursor.All(ctx, &alumni); err != nil {
		return nil, err
	}
	return alumni, nil
}

// ===========================================================
// GET BY ID
// ===========================================================
func (r *AlumniRepository) GetByID(ctx context.Context, id string) (models.Alumni, error) {
	var a models.Alumni
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return a, errors.New("id tidak valid")
	}

	err = r.Collection.FindOne(ctx, bson.M{"_id": objID}).Decode(&a)
	if err != nil {
		return a, err
	}
	return a, nil
}

// ===========================================================
// CREATE
// ===========================================================
func (r *AlumniRepository) Create(ctx context.Context, req models.CreateAlumniRequest) (string, error) {
	data := bson.M{
		"nim":          req.NIM,
		"nama":         req.Nama,
		"jurusan":      req.Jurusan,
		"angkatan":     req.Angkatan,
		"tahun_lulus":  req.TahunLulus,
		"email":        req.Email,
		"no_telepon":   req.NoTelepon,
		"alamat":       req.Alamat,
		"user_id":      req.UserID,
		"created_at":   time.Now(),
		"updated_at":   time.Now(),
	}

	result, err := r.Collection.InsertOne(ctx, data)
	if err != nil {
		return "", err
	}
	return result.InsertedID.(primitive.ObjectID).Hex(), nil
}

// ===========================================================
// UPDATE
// ===========================================================
func (r *AlumniRepository) Update(ctx context.Context, id string, req models.UpdateAlumniRequest) error {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return errors.New("id tidak valid")
	}

	update := bson.M{
		"$set": bson.M{
			"nama":         req.Nama,
			"jurusan":      req.Jurusan,
			"angkatan":     req.Angkatan,
			"tahun_lulus":  req.TahunLulus,
			"email":        req.Email,
			"no_telepon":   req.NoTelepon,
			"alamat":       req.Alamat,
			"updated_at":   time.Now(),
		},
	}

	res, err := r.Collection.UpdateOne(ctx, bson.M{"_id": objID}, update)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return errors.New("alumni tidak ditemukan")
	}
	return nil
}

// ===========================================================
// DELETE
// ===========================================================
func (r *AlumniRepository) Delete(ctx context.Context, id string) error {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return errors.New("id tidak valid")
	}

	res, err := r.Collection.DeleteOne(ctx, bson.M{"_id": objID})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return errors.New("alumni tidak ditemukan")
	}
	return nil
}

// ===========================================================
// COUNT BY TAHUN LULUS
// ===========================================================
func (r *AlumniRepository) CountByTahunLulus(ctx context.Context, tahun int) (int64, error) {
	count, err := r.Collection.CountDocuments(ctx, bson.M{"tahun_lulus": tahun})
	return count, err
}

// ===========================================================
// GET BY GAJI RANGE
// (Diasumsikan punya subdokumen pekerjaan dengan field gaji_min & gaji_max)
// ===========================================================
func (r *AlumniRepository) GetByGajiRange(ctx context.Context, min, max int) ([]models.AlumniPekerjaan, error) {
	filter := bson.M{
		"pekerjaan.gaji_min": bson.M{"$gte": min},
		"pekerjaan.gaji_max": bson.M{"$lte": max},
	}
	cursor, err := r.Collection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var result []models.AlumniPekerjaan
	if err = cursor.All(ctx, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ===========================================================
// PAGINATION + SEARCH
// ===========================================================
func (r *AlumniRepository) GetPaginated(ctx context.Context, search, sortBy, order string, limit, skip int64) ([]models.AlumniPekerjaan, error) {
	sortOrder := 1
	if order == "desc" {
		sortOrder = -1
	}

	filter := bson.M{}
	if search != "" {
		filter = bson.M{
			"$or": []bson.M{
				{"nama": bson.M{"$regex": search, "$options": "i"}},
				{"pekerjaan.posisi_jabatan": bson.M{"$regex": search, "$options": "i"}},
			},
		}
	}

	opts := options.Find().
		SetSkip(skip).
		SetLimit(limit).
		SetSort(bson.D{{Key: sortBy, Value: sortOrder}})

	cursor, err := r.Collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var alumni []models.AlumniPekerjaan
	if err = cursor.All(ctx, &alumni); err != nil {
		return nil, err
	}
	return alumni, nil
}

func (r *AlumniRepository) CountSearch(ctx context.Context, search string) (int64, error) {
	filter := bson.M{}
	if search != "" {
		filter = bson.M{
			"$or": []bson.M{
				{"nama": bson.M{"$regex": search, "$options": "i"}},
				{"pekerjaan.posisi_jabatan": bson.M{"$regex": search, "$options": "i"}},
			},
		}
	}
	return r.Collection.CountDocuments(ctx, filter)
}

// ===========================================================
// GET TWO JOBS (alumni dengan 2 pekerjaan)
// ===========================================================
func (r *AlumniRepository) GetTwoJobs(ctx context.Context) ([]models.GetTwoJobs, error) {
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"pekerjaan": bson.M{"$exists": true}}}},
		{{Key: "$project", Value: bson.M{
			"nama": 1, "nim": 1,
			"jumlah_pekerjaan": bson.M{"$size": "$pekerjaan"},
		}}},
		{{Key: "$match", Value: bson.M{"jumlah_pekerjaan": 2}}},
	}

	cursor, err := r.Collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var result []models.GetTwoJobs
	if err = cursor.All(ctx, &result); err != nil {
		return nil, err
	}
	return result, nil
}
