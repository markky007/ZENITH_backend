package audit

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type AuditLog struct {
	ID        uint      `gorm:"primarykey"`
	CreatedAt time.Time `gorm:"index"`
	UserID    uuid.UUID `gorm:"type:uuid;index"`
	Action    string    `gorm:"index"` // "POST /api/orders"
	IPAddress string

	Payload   datatypes.JSON // Masked payload snapshot
}
