package models

import "time"

type User struct {
	ID           uint64    `json:"id"`
	Role         string    `json:"role"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

const (
	RoleUser    = "user"
	RoleAdmin   = "admin"
	Available   = "available"
	Maintenance = "maintenance"
)

type Equipment struct {
	ID          uint64    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (Equipment) TableName() string { return "equipment" }

type Booking struct {
	ID          uint64    `json:"id"`
	UserID      uint64    `json:"user_id"`
	EquipmentID uint64    `json:"equipment_id"`
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Equipment   Equipment `gorm:"foreignKey:EquipmentID" json:"equipment,omitempty"`
}

// Сессия хранит только случайный jti, но не сам JWT.
type Session struct {
	ID        string `gorm:"primaryKey"`
	UserID    uint64
	ExpiresAt time.Time
}

type Favorite struct {
	UserID      uint64 `gorm:"primaryKey"`
	EquipmentID uint64 `gorm:"primaryKey"`
	CreatedAt   time.Time
}

func (Favorite) TableName() string { return "favorites" }
