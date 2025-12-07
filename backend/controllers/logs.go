package controllers

import (
	"net/http"
	"strconv"
	"zakatchain/middleware"
	"zakatchain/models"

	"github.com/gin-gonic/gin"
)

// GetLogs returns system logs (admin or user's own logs)
func GetLogs(c *gin.Context) {
	userID, _ := middleware.GetUserID(c)

	// Parse pagination
	page := 1
	limit := 50

	if p := c.Query("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			page = parsed
		}
	}

	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 100 {
			limit = parsed
		}
	}

	action := c.Query("action")

	// Build query
	query := models.DB.Model(&models.SystemLog{})

	// Filter by user (show only own logs)
	query = query.Where("user_id = ?", userID)

	// Filter by action if provided
	if action != "" {
		query = query.Where("action = ?", action)
	}

	// Get total count
	var total int64
	query.Count(&total)

	// Get paginated logs
	var logs []models.SystemLog
	offset := (page - 1) * limit
	if err := query.Order("created_at desc").Limit(limit).Offset(offset).Find(&logs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get logs"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"logs":        logs,
		"total":       total,
		"page":        page,
		"limit":       limit,
		"total_pages": (int(total) + limit - 1) / limit,
	})
}

// GetAllLogs returns all system logs (admin only - for now, any authenticated user)
func GetAllLogs(c *gin.Context) {
	// In production, you'd check if user is admin
	// For now, we'll allow it

	page := 1
	limit := 50

	if p := c.Query("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			page = parsed
		}
	}

	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 100 {
			limit = parsed
		}
	}

	action := c.Query("action")
	success := c.Query("success")

	// Build query
	query := models.DB.Model(&models.SystemLog{})

	if action != "" {
		query = query.Where("action = ?", action)
	}

	if success != "" {
		if success == "true" {
			query = query.Where("success = ?", true)
		} else if success == "false" {
			query = query.Where("success = ?", false)
		}
	}

	// Get total count
	var total int64
	query.Count(&total)

	// Get paginated logs
	var logs []models.SystemLog
	offset := (page - 1) * limit
	if err := query.Order("created_at desc").Limit(limit).Offset(offset).Find(&logs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get logs"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"logs":        logs,
		"total":       total,
		"page":        page,
		"limit":       limit,
		"total_pages": (int(total) + limit - 1) / limit,
	})
}

// GetLogActions returns all available log actions
func GetLogActions(c *gin.Context) {
	var actions []string
	models.DB.Model(&models.SystemLog{}).Distinct("action").Pluck("action", &actions)

	c.JSON(http.StatusOK, gin.H{
		"actions": actions,
	})
}

// GetLogStats returns log statistics
func GetLogStats(c *gin.Context) {
	var total, successCount, failureCount int64

	models.DB.Model(&models.SystemLog{}).Count(&total)
	models.DB.Model(&models.SystemLog{}).Where("success = ?", true).Count(&successCount)
	models.DB.Model(&models.SystemLog{}).Where("success = ?", false).Count(&failureCount)

	// Count by action
	var actionStats []struct {
		Action string
		Count  int64
	}
	models.DB.Model(&models.SystemLog{}).
		Select("action, COUNT(*) as count").
		Group("action").
		Order("count desc").
		Limit(10).
		Scan(&actionStats)

	c.JSON(http.StatusOK, gin.H{
		"total":         total,
		"success_count": successCount,
		"failure_count": failureCount,
		"top_actions":   actionStats,
	})
}
