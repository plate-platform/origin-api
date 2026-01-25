package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/plate-platform/origin-api/internal/models"
)

// handleListPlatforms returns all platforms
func (s *Server) handleListPlatforms(c *gin.Context) {
	platforms := s.services.ListPlatforms()

	c.JSON(http.StatusOK, gin.H{
		"platforms": platforms,
		"total":     len(platforms),
	})
}

// handleCreatePlatform creates a new platform
func (s *Server) handleCreatePlatform(c *gin.Context) {
	var req models.CreatePlatformRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request body",
			"details": err.Error(),
		})
		return
	}

	platform, err := s.services.CreatePlatform(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to create platform",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"platform": platform,
		"message":  "Platform created and manifests pushed to GitOps repository",
	})
}

// handleGetPlatform returns a specific platform
func (s *Server) handleGetPlatform(c *gin.Context) {
	id := c.Param("id")

	platform, err := s.services.GetPlatform(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"platform": platform,
	})
}

// handleUpdatePlatform updates an existing platform
func (s *Server) handleUpdatePlatform(c *gin.Context) {
	id := c.Param("id")

	var req models.UpdatePlatformRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request body",
			"details": err.Error(),
		})
		return
	}

	platform, err := s.services.UpdatePlatform(id, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to update platform",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"platform": platform,
		"message":  "Platform updated and manifests pushed to GitOps repository",
	})
}

// handleDeletePlatform deletes a platform
func (s *Server) handleDeletePlatform(c *gin.Context) {
	id := c.Param("id")

	if err := s.services.DeletePlatform(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to delete platform",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Platform deleted and manifests removed from GitOps repository",
	})
}

// handleGetStats returns platform statistics
func (s *Server) handleGetStats(c *gin.Context) {
	stats := s.services.GetStats()
	c.JSON(http.StatusOK, stats)
}

// handleGetGitOpsSettings returns the global GitOps configuration
func (s *Server) handleGetGitOpsSettings(c *gin.Context) {
	settings := s.services.GetGitOpsSettings()
	c.JSON(http.StatusOK, settings)
}

// handleUpdateGitOpsSettings updates the global GitOps configuration
func (s *Server) handleUpdateGitOpsSettings(c *gin.Context) {
	var req models.UpdateGitOpsSettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request body",
			"details": err.Error(),
		})
		return
	}

	settings, err := s.services.UpdateGitOpsSettings(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to update GitOps settings",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"settings": settings,
		"message":  "GitOps settings updated successfully",
	})
}

// ===== Platform Status Handlers =====

// handleGetPlatformStatus returns the status of a platform by ID
func (s *Server) handleGetPlatformStatus(c *gin.Context) {
	id := c.Param("id")

	// First get the platform to get its name
	platform, err := s.services.GetPlatform(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Platform not found",
		})
		return
	}

	// Get status by platform name
	status, events, err := s.services.GetPlatformStatus(platform.Name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to get platform status",
			"details": err.Error(),
		})
		return
	}

	// If no status found, return a mock/default status
	if status == nil {
		status = s.services.GetMockPlatformStatus(platform)
		events = s.services.GetMockPlatformEvents(platform.Name)
	}

	c.JSON(http.StatusOK, models.PlatformStatusResponse{
		Status: status,
		Events: events,
	})
}

// handleGetPlatformStatusByName returns the status of a platform by name
func (s *Server) handleGetPlatformStatusByName(c *gin.Context) {
	name := c.Param("name")

	// Get status by platform name
	status, events, err := s.services.GetPlatformStatus(name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to get platform status",
			"details": err.Error(),
		})
		return
	}

	// If no status found, try to get platform and create mock status
	if status == nil {
		platform := s.services.GetPlatformByName(name)
		if platform == nil {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Platform not found",
			})
			return
		}
		status = s.services.GetMockPlatformStatus(platform)
		events = s.services.GetMockPlatformEvents(platform.Name)
	}

	c.JSON(http.StatusOK, models.PlatformStatusResponse{
		Status: status,
		Events: events,
	})
}

// handleListPlatformStatuses returns all platform statuses
func (s *Server) handleListPlatformStatuses(c *gin.Context) {
	statuses, err := s.services.ListPlatformStatuses()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to list platform statuses",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"statuses": statuses,
		"total":    len(statuses),
	})
}

// handleGetCloudProviders returns the list of supported cloud providers
func (s *Server) handleGetCloudProviders(c *gin.Context) {
	providers := models.GetCloudProviders()
	
	c.JSON(http.StatusOK, gin.H{
		"providers": providers,
		"total":     len(providers),
	})
}
