package repository

import (
	"golang-restsec/internal/entity"

	"gorm.io/gorm"
)

// AddressRepository interface defines address data access methods
type AddressRepository interface {
	Create(address *entity.Address) error
	GetByID(id uint) (*entity.Address, error)
	GetByUserID(userID uint) ([]entity.Address, error)
	GetAll(limit, offset int) ([]entity.Address, error)
	Update(address *entity.Address) error
	Delete(id uint) error
	SetDefaultAddress(userID, addressID uint) error
	GetDefaultAddress(userID uint) (*entity.Address, error)
	Count() (int64, error)
}

// addressRepository implements AddressRepository interface
type addressRepository struct {
	db *gorm.DB
}

// NewAddressRepository creates a new address repository instance
func NewAddressRepository(db *gorm.DB) AddressRepository {
	return &addressRepository{db: db}
}

// Create creates a new address
func (r *addressRepository) Create(address *entity.Address) error {
	return r.db.Create(address).Error
}

// GetByID retrieves an address by ID with user information
func (r *addressRepository) GetByID(id uint) (*entity.Address, error) {
	var address entity.Address
	err := r.db.Preload("User").First(&address, id).Error
	if err != nil {
		return nil, err
	}
	return &address, nil
}

// GetByUserID retrieves all addresses for a specific user
func (r *addressRepository) GetByUserID(userID uint) ([]entity.Address, error) {
	var addresses []entity.Address
	err := r.db.Where("user_id = ?", userID).Find(&addresses).Error
	return addresses, err
}

// GetAll retrieves all addresses with pagination
func (r *addressRepository) GetAll(limit, offset int) ([]entity.Address, error) {
	var addresses []entity.Address
	err := r.db.Preload("User").Limit(limit).Offset(offset).Find(&addresses).Error
	return addresses, err
}

// Update updates an address
func (r *addressRepository) Update(address *entity.Address) error {
	return r.db.Save(address).Error
}

// Delete soft deletes an address
func (r *addressRepository) Delete(id uint) error {
	return r.db.Delete(&entity.Address{}, id).Error
}

// SetDefaultAddress sets an address as default for a user
func (r *addressRepository) SetDefaultAddress(userID, addressID uint) error {
	// Start a transaction
	return r.db.Transaction(func(tx *gorm.DB) error {
		// First, unset all default addresses for the user
		if err := tx.Model(&entity.Address{}).Where("user_id = ?", userID).Update("is_default", false).Error; err != nil {
			return err
		}
		
		// Then set the specified address as default
		return tx.Model(&entity.Address{}).Where("id = ? AND user_id = ?", addressID, userID).Update("is_default", true).Error
	})
}

// GetDefaultAddress retrieves the default address for a user
func (r *addressRepository) GetDefaultAddress(userID uint) (*entity.Address, error) {
	var address entity.Address
	err := r.db.Where("user_id = ? AND is_default = ?", userID, true).First(&address).Error
	if err != nil {
		return nil, err
	}
	return &address, nil
}

// Count returns the total number of addresses
func (r *addressRepository) Count() (int64, error) {
	var count int64
	err := r.db.Model(&entity.Address{}).Count(&count).Error
	return count, err
}