package auth

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RoleName string

const (
	RoleCustomer RoleName = "CUSTOMER"
	RoleStaff    RoleName = "STAFF"
	RoleManager  RoleName = "MANAGER"
	RoleAdmin    RoleName = "ADMIN"
)

// User represents the users in the system
type User struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
	Email     string         `gorm:"unique;not null"`
	Password  string         `gorm:"not null"` // Hashed password
	Name      string
	Roles     []Role `gorm:"many2many:user_roles;"`
}

// Role represents the RBAC roles
type Role struct {
	ID   uint `gorm:"primaryKey"`
	Name RoleName `gorm:"unique;not null"`
}

