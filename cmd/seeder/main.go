package main

import (
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"shopex/internal/feature_product"
)

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "host=localhost user=shopex_user password=shopex_password dbname=shopex_db port=5432 sslmode=disable TimeZone=UTC"
	}

	log.Println("Connecting to database...")
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	log.Println("Migrating product tables...")
	if err := db.AutoMigrate(&feature_product.Category{}, &feature_product.Product{}); err != nil {
		log.Fatalf("Migration failed: %v", err)
	}

	log.Println("Seeding Database...")

	// 1. Create Categories
	categories := []feature_product.Category{
		{Name: "Electronics", Description: "Gadgets and tech"},
		{Name: "Clothing", Description: "Apparel and accessories"},
		{Name: "Home & Kitchen", Description: "Appliances and decor"},
	}

	for i := range categories {
		// Use FirstOrCreate to avoid duplicates if run multiple times
		db.Where(feature_product.Category{Name: categories[i].Name}).FirstOrCreate(&categories[i])
	}
	
	if len(categories) == 0 || categories[0].ID == 0 {
		log.Fatalf("Failed to seed categories")
	}

	// 2. Create Products
	products := []feature_product.Product{
		{
			Name:        "MacBook Pro 16",
			Description: "M3 Max Chip, 32GB RAM",
			Price:       45000000.00,
			Stock:       10,
			Version:     1,
			CategoryID:  categories[0].ID,
		},
		{
			Name:        "AirPods Pro 2",
			Description: "Noise Cancelling Wireless Earbuds",
			Price:       3500000.00,
			Stock:       50,
			Version:     1,
			CategoryID:  categories[0].ID,
		},
		{
			Name:        "Basic T-Shirt",
			Description: "100% Cotton, Black, L",
			Price:       150000.00,
			Stock:       100,
			Version:     1,
			CategoryID:  categories[1].ID,
		},
		{
			Name:        "Coffee Maker",
			Description: "Automatic Espresso Machine",
			Price:       2500000.00,
			Stock:       5,
			Version:     1,
			CategoryID:  categories[2].ID,
		},
	}

	for i := range products {
		db.Where(feature_product.Product{Name: products[i].Name}).FirstOrCreate(&products[i])
	}

	log.Println("✅ Database successfully seeded!")
	log.Println("Seeded Products:")
	for _, p := range products {
		log.Printf(" - ID: %d | %s | Stock: %d | Price: Rp%.2f\n", p.ID, p.Name, p.Stock, p.Price)
	}
}
