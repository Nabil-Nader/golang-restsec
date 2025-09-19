package controller

import (
	"net/http"
	"strconv"

	"golang-restsec/internal/entity"
	"golang-restsec/internal/service"

	"github.com/gin-gonic/gin"
)

// AddressController handles address-related HTTP requests
type AddressController struct {
	addressService service.AddressService
}

// NewAddressController creates a new address controller instance
func NewAddressController(addressService service.AddressService) *AddressController {
	return &AddressController{
		addressService: addressService,
	}
}

// GetAddresses handles GET /api/v1/addresses
func (ac *AddressController) GetAddresses(c *gin.Context) {
	// Parse pagination parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	addresses, pagination, err := ac.addressService.GetAllAddresses(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":     "success",
		"data":       addresses,
		"pagination": pagination,
	})
}

// GetAddress handles GET /api/v1/addresses/:id
func (ac *AddressController) GetAddress(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Invalid address ID",
		})
		return
	}

	address, err := ac.addressService.GetAddressByID(uint(id))
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err.Error() == "address not found" {
			statusCode = http.StatusNotFound
		}
		c.JSON(statusCode, gin.H{
			"status":  "error",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   address,
	})
}

// GetUserAddresses handles GET /api/v1/users/:user_id/addresses
func (ac *AddressController) GetUserAddresses(c *gin.Context) {
	userIDParam := c.Param("user_id")
	userID, err := strconv.ParseUint(userIDParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Invalid user ID",
		})
		return
	}

	addresses, err := ac.addressService.GetAddressesByUserID(uint(userID))
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err.Error() == "user not found" {
			statusCode = http.StatusNotFound
		}
		c.JSON(statusCode, gin.H{
			"status":  "error",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   addresses,
	})
}

// CreateAddress handles POST /api/v1/addresses
func (ac *AddressController) CreateAddress(c *gin.Context) {
	var requestBody struct {
		UserID    uint                `json:"user_id" binding:"required"`
		Type      entity.AddressType  `json:"type" binding:"required,oneof=home work shipping billing"`
		Street    string              `json:"street" binding:"required,min=5,max=255"`
		City      string              `json:"city" binding:"required,min=2,max=100"`
		State     string              `json:"state" binding:"required,min=2,max=100"`
		ZipCode   string              `json:"zip_code" binding:"required,min=3,max=20"`
		Country   string              `json:"country" binding:"max=100"`
		IsDefault bool                `json:"is_default"`
	}

	if err := c.ShouldBindJSON(&requestBody); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": err.Error(),
		})
		return
	}

	address, err := ac.addressService.CreateAddress(
		requestBody.UserID,
		requestBody.Type,
		requestBody.Street,
		requestBody.City,
		requestBody.State,
		requestBody.ZipCode,
		requestBody.Country,
		requestBody.IsDefault,
	)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err.Error() == "user not found" {
			statusCode = http.StatusNotFound
		} else if err.Error() == "invalid address type" {
			statusCode = http.StatusBadRequest
		}
		c.JSON(statusCode, gin.H{
			"status":  "error",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status": "success",
		"data":   address,
	})
}

// UpdateAddress handles PUT /api/v1/addresses/:id
func (ac *AddressController) UpdateAddress(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Invalid address ID",
		})
		return
	}

	var requestBody struct {
		Type      entity.AddressType `json:"type" binding:"required,oneof=home work shipping billing"`
		Street    string             `json:"street" binding:"required,min=5,max=255"`
		City      string             `json:"city" binding:"required,min=2,max=100"`
		State     string             `json:"state" binding:"required,min=2,max=100"`
		ZipCode   string             `json:"zip_code" binding:"required,min=3,max=20"`
		Country   string             `json:"country" binding:"max=100"`
		IsDefault bool               `json:"is_default"`
	}

	if err := c.ShouldBindJSON(&requestBody); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": err.Error(),
		})
		return
	}

	address, err := ac.addressService.UpdateAddress(
		uint(id),
		requestBody.Type,
		requestBody.Street,
		requestBody.City,
		requestBody.State,
		requestBody.ZipCode,
		requestBody.Country,
		requestBody.IsDefault,
	)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err.Error() == "address not found" {
			statusCode = http.StatusNotFound
		} else if err.Error() == "invalid address type" {
			statusCode = http.StatusBadRequest
		}
		c.JSON(statusCode, gin.H{
			"status":  "error",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   address,
	})
}

// DeleteAddress handles DELETE /api/v1/addresses/:id
func (ac *AddressController) DeleteAddress(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Invalid address ID",
		})
		return
	}

	err = ac.addressService.DeleteAddress(uint(id))
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err.Error() == "address not found" {
			statusCode = http.StatusNotFound
		}
		c.JSON(statusCode, gin.H{
			"status":  "error",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Address deleted successfully",
	})
}

// SetDefaultAddress handles PUT /api/v1/users/:user_id/addresses/:address_id/default
func (ac *AddressController) SetDefaultAddress(c *gin.Context) {
	userIDParam := c.Param("user_id")
	userID, err := strconv.ParseUint(userIDParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Invalid user ID",
		})
		return
	}

	addressIDParam := c.Param("address_id")
	addressID, err := strconv.ParseUint(addressIDParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Invalid address ID",
		})
		return
	}

	err = ac.addressService.SetDefaultAddress(uint(userID), uint(addressID))
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err.Error() == "address not found" || err.Error() == "address does not belong to the specified user" {
			statusCode = http.StatusNotFound
		}
		c.JSON(statusCode, gin.H{
			"status":  "error",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Default address set successfully",
	})
}

// GetDefaultAddress handles GET /api/v1/users/:user_id/addresses/default
func (ac *AddressController) GetDefaultAddress(c *gin.Context) {
	userIDParam := c.Param("user_id")
	userID, err := strconv.ParseUint(userIDParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Invalid user ID",
		})
		return
	}

	address, err := ac.addressService.GetDefaultAddress(uint(userID))
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err.Error() == "user not found" || err.Error() == "no default address found" {
			statusCode = http.StatusNotFound
		}
		c.JSON(statusCode, gin.H{
			"status":  "error",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   address,
	})
}