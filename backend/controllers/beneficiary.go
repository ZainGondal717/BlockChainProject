package controllers

import (
	"net/http"
	"zakatchain/middleware"
	"zakatchain/models"

	"github.com/gin-gonic/gin"
)

// GetBeneficiaries returns all beneficiaries for the user
func GetBeneficiaries(c *gin.Context) {
	userID, _ := middleware.GetUserID(c)

	var beneficiaries []models.Beneficiary
	if err := models.DB.Where("user_id = ?", userID).Order("is_favorite desc, name asc").Find(&beneficiaries).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get beneficiaries"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"beneficiaries": beneficiaries,
		"count":         len(beneficiaries),
	})
}

// AddBeneficiary adds a new beneficiary
func AddBeneficiary(c *gin.Context) {
	userID, _ := middleware.GetUserID(c)

	var req struct {
		Name       string `json:"name" binding:"required"`
		WalletID   string `json:"wallet_id" binding:"required"`
		Note       string `json:"note"`
		IsFavorite bool   `json:"is_favorite"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	beneficiary := models.Beneficiary{
		UserID:     userID,
		Name:       req.Name,
		WalletID:   req.WalletID,
		Note:       req.Note,
		IsFavorite: req.IsFavorite,
	}

	if err := models.DB.Create(&beneficiary).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add beneficiary"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":     "Beneficiary added successfully",
		"beneficiary": beneficiary,
	})
}

// UpdateBeneficiary updates an existing beneficiary
func UpdateBeneficiary(c *gin.Context) {
	userID, _ := middleware.GetUserID(c)
	beneficiaryID := c.Param("id")

	var beneficiary models.Beneficiary
	if err := models.DB.Where("id = ? AND user_id = ?", beneficiaryID, userID).First(&beneficiary).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Beneficiary not found"})
		return
	}

	var req struct {
		Name       *string `json:"name"`
		Note       *string `json:"note"`
		IsFavorite *bool   `json:"is_favorite"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Name != nil {
		beneficiary.Name = *req.Name
	}
	if req.Note != nil {
		beneficiary.Note = *req.Note
	}
	if req.IsFavorite != nil {
		beneficiary.IsFavorite = *req.IsFavorite
	}

	if err := models.DB.Save(&beneficiary).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update beneficiary"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":     "Beneficiary updated successfully",
		"beneficiary": beneficiary,
	})
}

// DeleteBeneficiary deletes a beneficiary
func DeleteBeneficiary(c *gin.Context) {
	userID, _ := middleware.GetUserID(c)
	beneficiaryID := c.Param("id")

	result := models.DB.Where("id = ? AND user_id = ?", beneficiaryID, userID).Delete(&models.Beneficiary{})
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete beneficiary"})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Beneficiary not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Beneficiary deleted successfully"})
}
