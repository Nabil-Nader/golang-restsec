package service

import (
	"errors"
	"fmt"

	"golang-restsec/internal/entity"
	"golang-restsec/internal/repository"

	"gorm.io/gorm"
)

// AddressService interface defines address business logic methods
type AddressService interface {
	CreateAddress(userID uint, addressType entity.AddressType, street, city, state, zipCode, country string, isDefault bool) (*entity.Address, error)
	GetAddressByID(id uint) (*entity.Address, error)
	GetAddressesByUserID(userID uint) ([]entity.Address, error)
	GetAllAddresses(page, pageSize int) ([]entity.Address, *PaginationInfo, error)
	UpdateAddress(id uint, addressType entity.AddressType, street, city, state, zipCode, country string, isDefault bool) (*entity.Address, error)
	DeleteAddress(id uint) error
	SetDefaultAddress(userID, addressID uint) error
	GetDefaultAddress(userID uint) (*entity.Address, error)
}

// addressService implements AddressService interface
type addressService struct {
	addressRepo repository.AddressRepository
	userRepo    repository.UserRepository
}

// NewAddressService creates a new address service instance
func NewAddressService(addressRepo repository.AddressRepository, userRepo repository.UserRepository) AddressService {
	return &addressService{
		addressRepo: addressRepo,
		userRepo:    userRepo,
	}
}

// CreateAddress creates a new address with validation
func (s *addressService) CreateAddress(userID uint, addressType entity.AddressType, street, city, state, zipCode, country string, isDefault bool) (*entity.Address, error) {
	// Validate input
	if userID == 0 {
		return nil, errors.New("user ID is required")
	}
	if street == "" || city == "" || state == "" || zipCode == "" {
		return nil, errors.New("street, city, state, and zip code are required")
	}
	if country == "" {
		country = "USA" // Default country
	}

	// Validate address type
	if !isValidAddressType(addressType) {
		return nil, errors.New("invalid address type")
	}

	// Check if user exists
	_, err := s.userRepo.GetByID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, fmt.Errorf("failed to verify user: %w", err)
	}

	// Create address entity
	address := &entity.Address{
		UserID:    userID,
		Type:      addressType,
		Street:    street,
		City:      city,
		State:     state,
		ZipCode:   zipCode,
		Country:   country,
		IsDefault: isDefault,
	}

	// If this is set as default, unset other default addresses for the user
	if isDefault {
		if err := s.addressRepo.SetDefaultAddress(userID, 0); err != nil {
			return nil, fmt.Errorf("failed to unset other default addresses: %w", err)
		}
	}

	// Save to database
	if err := s.addressRepo.Create(address); err != nil {
		return nil, fmt.Errorf("failed to create address: %w", err)
	}

	// If this is the default address, update it after creation
	if isDefault {
		if err := s.addressRepo.SetDefaultAddress(userID, address.ID); err != nil {
			return nil, fmt.Errorf("failed to set as default address: %w", err)
		}
	}

	return address, nil
}

// GetAddressByID retrieves an address by ID
func (s *addressService) GetAddressByID(id uint) (*entity.Address, error) {
	if id == 0 {
		return nil, errors.New("invalid address ID")
	}

	address, err := s.addressRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("address not found")
		}
		return nil, fmt.Errorf("failed to get address: %w", err)
	}

	return address, nil
}

// GetAddressesByUserID retrieves all addresses for a specific user
func (s *addressService) GetAddressesByUserID(userID uint) ([]entity.Address, error) {
	if userID == 0 {
		return nil, errors.New("invalid user ID")
	}

	// Check if user exists
	_, err := s.userRepo.GetByID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, fmt.Errorf("failed to verify user: %w", err)
	}

	addresses, err := s.addressRepo.GetByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get addresses: %w", err)
	}

	return addresses, nil
}

// GetAllAddresses retrieves all addresses with pagination
func (s *addressService) GetAllAddresses(page, pageSize int) ([]entity.Address, *PaginationInfo, error) {
	// Set default values
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	// Calculate offset
	offset := (page - 1) * pageSize

	// Get addresses
	addresses, err := s.addressRepo.GetAll(pageSize, offset)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get addresses: %w", err)
	}

	// Get total count
	total, err := s.addressRepo.Count()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to count addresses: %w", err)
	}

	// Calculate total pages
	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))

	pagination := &PaginationInfo{
		Page:       page,
		PageSize:   pageSize,
		Total:      total,
		TotalPages: totalPages,
	}

	return addresses, pagination, nil
}

// UpdateAddress updates an address
func (s *addressService) UpdateAddress(id uint, addressType entity.AddressType, street, city, state, zipCode, country string, isDefault bool) (*entity.Address, error) {
	if id == 0 {
		return nil, errors.New("invalid address ID")
	}
	if street == "" || city == "" || state == "" || zipCode == "" {
		return nil, errors.New("street, city, state, and zip code are required")
	}
	if country == "" {
		country = "USA"
	}

	// Validate address type
	if !isValidAddressType(addressType) {
		return nil, errors.New("invalid address type")
	}

	// Get existing address
	address, err := s.addressRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("address not found")
		}
		return nil, fmt.Errorf("failed to get address: %w", err)
	}

	// Update address fields
	address.Type = addressType
	address.Street = street
	address.City = city
	address.State = state
	address.ZipCode = zipCode
	address.Country = country
	address.IsDefault = isDefault

	// If this is set as default, unset other default addresses for the user
	if isDefault {
		if err := s.addressRepo.SetDefaultAddress(address.UserID, address.ID); err != nil {
			return nil, fmt.Errorf("failed to set as default address: %w", err)
		}
	}

	// Save changes
	if err := s.addressRepo.Update(address); err != nil {
		return nil, fmt.Errorf("failed to update address: %w", err)
	}

	return address, nil
}

// DeleteAddress deletes an address
func (s *addressService) DeleteAddress(id uint) error {
	if id == 0 {
		return errors.New("invalid address ID")
	}

	// Check if address exists
	_, err := s.addressRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("address not found")
		}
		return fmt.Errorf("failed to get address: %w", err)
	}

	// Delete address
	if err := s.addressRepo.Delete(id); err != nil {
		return fmt.Errorf("failed to delete address: %w", err)
	}

	return nil
}

// SetDefaultAddress sets an address as default for a user
func (s *addressService) SetDefaultAddress(userID, addressID uint) error {
	if userID == 0 || addressID == 0 {
		return errors.New("invalid user ID or address ID")
	}

	// Check if address exists and belongs to the user
	address, err := s.addressRepo.GetByID(addressID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("address not found")
		}
		return fmt.Errorf("failed to get address: %w", err)
	}

	if address.UserID != userID {
		return errors.New("address does not belong to the specified user")
	}

	// Set as default
	if err := s.addressRepo.SetDefaultAddress(userID, addressID); err != nil {
		return fmt.Errorf("failed to set default address: %w", err)
	}

	return nil
}

// GetDefaultAddress retrieves the default address for a user
func (s *addressService) GetDefaultAddress(userID uint) (*entity.Address, error) {
	if userID == 0 {
		return nil, errors.New("invalid user ID")
	}

	// Check if user exists
	_, err := s.userRepo.GetByID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, fmt.Errorf("failed to verify user: %w", err)
	}

	address, err := s.addressRepo.GetDefaultAddress(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("no default address found")
		}
		return nil, fmt.Errorf("failed to get default address: %w", err)
	}

	return address, nil
}

// isValidAddressType validates the address type
func isValidAddressType(addressType entity.AddressType) bool {
	switch addressType {
	case entity.AddressTypeHome, entity.AddressTypeWork, entity.AddressTypeShipping, entity.AddressTypeBilling:
		return true
	default:
		return false
	}
}