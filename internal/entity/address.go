package entity

import (
	"time"

	"gorm.io/gorm"
)

// AddressType represents the type of address
type AddressType string

const (
	AddressTypeHome    AddressType = "home"
	AddressTypeWork    AddressType = "work"
	AddressTypeShipping AddressType = "shipping"
	AddressTypeBilling AddressType = "billing"
)

// Address represents an address in the system
type Address struct {
	ID        uint           `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID    uint           `json:"user_id" gorm:"not null;index" validate:"required"`
	Type      AddressType    `json:"type" gorm:"type:enum('home','work','shipping','billing');default:'home'" validate:"required,oneof=home work shipping billing"`
	Street    string         `json:"street" gorm:"type:varchar(255);not null" validate:"required,min=5,max=255"`
	City      string         `json:"city" gorm:"type:varchar(100);not null" validate:"required,min=2,max=100"`
	State     string         `json:"state" gorm:"type:varchar(100);not null" validate:"required,min=2,max=100"`
	ZipCode   string         `json:"zip_code" gorm:"type:varchar(20);not null" validate:"required,min=3,max=20"`
	Country   string         `json:"country" gorm:"type:varchar(100);not null;default:'USA'" validate:"required,min=2,max=100"`
	IsDefault bool           `json:"is_default" gorm:"default:false"`
	CreatedAt time.Time      `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time      `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
	
	// Relationships
	User User `json:"user,omitempty" gorm:"foreignKey:UserID;references:ID"`
}

// TableName specifies the table name for Address model
func (Address) TableName() string {
	return "addresses"
}