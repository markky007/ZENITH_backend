package database

import (
	"log"

	"github.com/yourname/backend/internal/audit"
	"github.com/yourname/backend/internal/auth"
	"github.com/yourname/backend/internal/order"
	"github.com/yourname/backend/internal/product"
)

func AutoMigrate() {
	err := DB.AutoMigrate(
		&auth.User{},
		&auth.Role{},
		&product.Category{},
		&product.Product{},
		&product.ProductVariant{},
		&order.Order{},
		&order.OrderItem{},
		&audit.AuditLog{},
	)
	if err != nil {
		log.Fatalf("Failed to auto migrate database: %v\n", err)
	}
	log.Println("Database AutoMigrated successfully")

	// Seed roles
	seedRoles()
}

func seedRoles() {
	roles := []auth.RoleName{
		auth.RoleCustomer,
		auth.RoleStaff,
		auth.RoleManager,
		auth.RoleAdmin,
	}

	for _, roleName := range roles {
		var role auth.Role
		err := DB.Where("name = ?", roleName).First(&role).Error
		if err != nil {
			// Role doesn't exist, create it
			DB.Create(&auth.Role{Name: roleName})
		}
	}
}
