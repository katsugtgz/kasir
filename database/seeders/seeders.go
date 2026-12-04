package seeders

import (
	"context"
	"os"

	laravel "go.laravel.com"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"kasir/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database},
}

func database(ctx context.Context) error {
	admin := models.User{Name: "Kasir Admin", Email: adminEmail(), Password: ""}
	hashed, err := hash.Make(ctx, adminPassword())
	if err != nil {
		return err
	}
	admin.Password = hashed

	if err := model.Create(ctx, &admin); err != nil {
		return err
	}

	categories := []string{"Makanan", "Minuman", "Alat Tulis"}
	ids := make(map[string]int64, len(categories))
	for _, name := range categories {
		category := models.ItemCategory{Name: name}
		if err := model.Create(ctx, &category); err != nil {
			return err
		}

		ids[name] = category.ID
	}

	items := []models.Item{
		{Name: "Nasi Goreng", SKU: "MKN-01", CategoryID: id(ids["Makanan"]), Price: 18000, Stock: 40},
		{Name: "Ayam Geprek", SKU: "MKN-02", CategoryID: id(ids["Makanan"]), Price: 21000, Stock: 35},
		{Name: "Mie Instan", SKU: "MKN-03", CategoryID: id(ids["Makanan"]), Price: 9000, Stock: 60},
		{Name: "Es Teh Manis", SKU: "MNM-01", CategoryID: id(ids["Minuman"]), Price: 5000, Stock: 100},
		{Name: "Kopi Susu", SKU: "MNM-02", CategoryID: id(ids["Minuman"]), Price: 15000, Stock: 50},
		{Name: "Air Mineral", SKU: "MNM-03", CategoryID: id(ids["Minuman"]), Price: 4000, Stock: 120},
		{Name: "Pulpen", SKU: "ATK-01", CategoryID: id(ids["Alat Tulis"]), Price: 3000, Stock: 80},
		{Name: "Buku Tulis", SKU: "ATK-02", CategoryID: id(ids["Alat Tulis"]), Price: 7000, Stock: 45},
	}

	for i := range items {
		if err := model.Create(ctx, &items[i]); err != nil {
			return err
		}
	}

	return nil
}

func id(value int64) *int64 {
	return &value
}

func adminEmail() string {
	if email := os.Getenv("KASIR_ADMIN_EMAIL"); email != "" {
		return email
	}

	return "admin@kasir.local"
}

func adminPassword() string {
	if password := os.Getenv("KASIR_ADMIN_PASSWORD"); password != "" {
		return password
	}

	return "kasir12345"
}
