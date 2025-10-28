package database

import (
    "context"
    "fmt"
    "log"
    "os"
    "time"

    "go.mongodb.org/mongo-driver/mongo"
    "go.mongodb.org/mongo-driver/mongo/options"
)

var MongoDB *mongo.Database

// ConnectMongoDB — inisialisasi koneksi MongoDB
func ConnectMongoDB() {
    uri := os.Getenv("MONGODB_URI")
    dbName := os.Getenv("DATABASE_NAME")

    if uri == "" || dbName == "" {
        log.Fatal("❌ MONGODB_URI atau DATABASE_NAME belum diset di file .env")
    }

    // Set opsi koneksi
    clientOptions := options.Client().
        ApplyURI(uri).
        SetMaxPoolSize(25)

    // Koneksi ke MongoDB
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    client, err := mongo.Connect(ctx, clientOptions)
    if err != nil {
        log.Fatalf("❌ Gagal konek ke MongoDB: %v", err)
    }

    // Ping untuk pastikan koneksi aktif
    if err := client.Ping(ctx, nil); err != nil {
        log.Fatalf("❌ Tidak bisa ping ke MongoDB: %v", err)
    }

    MongoDB = client.Database(dbName)
    fmt.Println("✅ Berhasil terhubung ke MongoDB →", dbName)
}
