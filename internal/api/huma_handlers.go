package api

import (
	"context"

	"github.com/danielgtaylor/huma/v2"
	"github.com/gin-gonic/gin"
	"github.com/plate-platform/origin-api/internal/models"
	"github.com/plate-platform/plate-auth-common/permissions"
)

// checkPermission verifies the user has the required permission
func checkPermission(ctx context.Context, permission string) error {
	ginCtx, ok := ctx.Value("gin").(gin.Context)
	if !ok {
		// If no gin context (auth disabled), allow access
		return nil
	}
	userPerms := permissions.GetUserPermissions(&ginCtx)
	if userPerms == nil {
		return huma.Error403Forbidden("Permission denied: no permissions found")
	}
	if !userPerms.Can(permission) {
		return huma.Error403Forbidden("Permission denied: requires " + permission)
	}
	return nil
}

// ===== Huma Operation Handlers =====
// These handlers use Huma's struct-based approach for automatic OpenAPI generation

// HandleHealthCheck handles GET /health
func (s *Server) HandleHealthCheck(ctx context.Context, input *struct{}) (*HealthResponse, error) {
	return &HealthResponse{
		Body: struct {
			Status string `json:"status" example:"healthy" doc:"Service health status"`
		}{
			Status: "healthy",
		},
	}, nil
}

// HandleListPlatforms handles GET /api/v1/platforms
func (s *Server) HandleListPlatforms(ctx context.Context, input *struct{}) (*ListPlatformsResponse, error) {
	platformPtrs := s.services.ListPlatforms()

	// Convert pointer slice to value slice
	platforms := make([]models.Platform, len(platformPtrs))
	for i, p := range platformPtrs {
		platforms[i] = *p
	}

	return &ListPlatformsResponse{
		Body: struct {
			Platforms []models.Platform `json:"platforms" doc:"List of platforms"`
			Total     int               `json:"total" example:"5" doc:"Total number of platforms"`
		}{
			Platforms: platforms,
			Total:     len(platforms),
		},
	}, nil
}

// HandleCreatePlatform handles POST /api/v1/platforms
func (s *Server) HandleCreatePlatform(ctx context.Context, input *CreatePlatformRequest) (*PlatformResponse, error) {
	// Check permission: origin:platforms:create
	if err := checkPermission(ctx, "origin:platforms:create"); err != nil {
		return nil, err
	}

	platform, err := s.services.CreatePlatform(&input.Body)
	if err != nil {
		return nil, huma.Error500InternalServerError("Failed to create platform", err)
	}

	return &PlatformResponse{
		Body: struct {
			Platform models.Platform `json:"platform" doc:"Platform details"`
			Message  string          `json:"message,omitempty" example:"Platform created successfully" doc:"Optional status message"`
		}{
			Platform: *platform,
			Message:  "Platform created and manifests pushed to GitOps repository",
		},
	}, nil
}

// HandleGetPlatform handles GET /api/v1/platforms/{id}
func (s *Server) HandleGetPlatform(ctx context.Context, input *GetPlatformRequest) (*PlatformResponse, error) {
	platform, err := s.services.GetPlatform(input.ID)
	if err != nil {
		return nil, huma.Error404NotFound("Platform not found", err)
	}

	return &PlatformResponse{
		Body: struct {
			Platform models.Platform `json:"platform" doc:"Platform details"`
			Message  string          `json:"message,omitempty" example:"Platform created successfully" doc:"Optional status message"`
		}{
			Platform: *platform,
		},
	}, nil
}

// HandleUpdatePlatform handles PUT /api/v1/platforms/{id}
func (s *Server) HandleUpdatePlatform(ctx context.Context, input *UpdatePlatformRequest) (*PlatformResponse, error) {
	// Check permission: origin:platforms:update
	if err := checkPermission(ctx, "origin:platforms:update"); err != nil {
		return nil, err
	}

	platform, err := s.services.UpdatePlatform(input.ID, &input.Body)
	if err != nil {
		return nil, huma.Error500InternalServerError("Failed to update platform", err)
	}

	return &PlatformResponse{
		Body: struct {
			Platform models.Platform `json:"platform" doc:"Platform details"`
			Message  string          `json:"message,omitempty" example:"Platform created successfully" doc:"Optional status message"`
		}{
			Platform: *platform,
			Message:  "Platform updated and manifests pushed to GitOps repository",
		},
	}, nil
}

// HandleDeletePlatform handles DELETE /api/v1/platforms/{id}
func (s *Server) HandleDeletePlatform(ctx context.Context, input *DeletePlatformRequest) (*MessageResponse, error) {
	// Check permission: origin:platforms:delete
	if err := checkPermission(ctx, "origin:platforms:delete"); err != nil {
		return nil, err
	}

	if err := s.services.DeletePlatform(input.ID); err != nil {
		return nil, huma.Error500InternalServerError("Failed to delete platform", err)
	}

	return &MessageResponse{
		Body: struct {
			Message string `json:"message" example:"Operation completed successfully" doc:"Human-readable message"`
		}{
			Message: "Platform deleted and manifests removed from GitOps repository",
		},
	}, nil
}

// HandleGetPlatformStatus handles GET /api/v1/platforms/{id}/status
func (s *Server) HandleGetPlatformStatus(ctx context.Context, input *GetPlatformStatusRequest) (*PlatformStatusApiResponse, error) {
	// First get the platform to get its name
	platform, err := s.services.GetPlatform(input.ID)
	if err != nil {
		return nil, huma.Error404NotFound("Platform not found")
	}

	// Get status by platform name
	status, events, err := s.services.GetPlatformStatus(platform.Name)
	if err != nil {
		return nil, huma.Error500InternalServerError("Failed to get platform status", err)
	}

	// If no status found, return a mock/default status
	if status == nil {
		status = s.services.GetMockPlatformStatus(platform)
		events = s.services.GetMockPlatformEvents(platform.Name)
	}

	return &PlatformStatusApiResponse{
		Body: models.PlatformStatusResponse{
			Status: status,
			Events: events,
		},
	}, nil
}

// HandleGetPlatformStatusByName handles GET /api/v1/platforms/name/{name}/status
func (s *Server) HandleGetPlatformStatusByName(ctx context.Context, input *GetPlatformStatusByNameRequest) (*PlatformStatusApiResponse, error) {
	// Get status by platform name
	status, events, err := s.services.GetPlatformStatus(input.Name)
	if err != nil {
		return nil, huma.Error500InternalServerError("Failed to get platform status", err)
	}

	// If no status found, try to get platform and create mock status
	if status == nil {
		platform := s.services.GetPlatformByName(input.Name)
		if platform == nil {
			return nil, huma.Error404NotFound("Platform not found")
		}
		status = s.services.GetMockPlatformStatus(platform)
		events = s.services.GetMockPlatformEvents(platform.Name)
	}

	return &PlatformStatusApiResponse{
		Body: models.PlatformStatusResponse{
			Status: status,
			Events: events,
		},
	}, nil
}

// HandleListPlatformStatuses handles GET /api/v1/platform-statuses
func (s *Server) HandleListPlatformStatuses(ctx context.Context, input *struct{}) (*ListPlatformStatusesResponse, error) {
	statuses, err := s.services.ListPlatformStatuses()
	if err != nil {
		return nil, huma.Error500InternalServerError("Failed to list platform statuses", err)
	}

	return &ListPlatformStatusesResponse{
		Body: struct {
			Statuses []models.PlatformStatus `json:"statuses" doc:"List of platform statuses"`
			Total    int                     `json:"total" example:"5" doc:"Total number of statuses"`
		}{
			Statuses: statuses,
			Total:    len(statuses),
		},
	}, nil
}

// HandleGetGitOpsSettings handles GET /api/v1/settings/gitops
func (s *Server) HandleGetGitOpsSettings(ctx context.Context, input *struct{}) (*GitOpsSettingsResponse, error) {
	settings := s.services.GetGitOpsSettings()
	return &GitOpsSettingsResponse{
		Body: *settings,
	}, nil
}

// HandleUpdateGitOpsSettings handles PUT /api/v1/settings/gitops
func (s *Server) HandleUpdateGitOpsSettings(ctx context.Context, input *UpdateGitOpsSettingsApiRequest) (*UpdateGitOpsSettingsResponse, error) {
	// Check permission: origin:settings:update (admin only)
	if err := checkPermission(ctx, "origin:settings:update"); err != nil {
		return nil, err
	}

	settings, err := s.services.UpdateGitOpsSettings(&input.Body)
	if err != nil {
		return nil, huma.Error500InternalServerError("Failed to update GitOps settings", err)
	}

	return &UpdateGitOpsSettingsResponse{
		Body: struct {
			Settings models.GitOpsSettings `json:"settings" doc:"Updated GitOps settings"`
			Message  string                `json:"message" example:"GitOps settings updated successfully" doc:"Status message"`
		}{
			Settings: *settings,
			Message:  "GitOps settings updated successfully",
		},
	}, nil
}

// HandleGetStats handles GET /api/v1/stats
func (s *Server) HandleGetStats(ctx context.Context, input *struct{}) (*StatsResponse, error) {
	stats := s.services.GetStats()

	return &StatsResponse{
		Body: struct {
			TotalPlatforms  int            `json:"total_platforms" example:"10" doc:"Total number of platforms"`
			HealthyCount    int            `json:"healthy_count" example:"8" doc:"Number of healthy platforms"`
			PendingCount    int            `json:"pending_count" example:"1" doc:"Number of pending platforms"`
			FailedCount     int            `json:"failed_count" example:"1" doc:"Number of failed platforms"`
			ByCloudProvider map[string]int `json:"by_cloud_provider" doc:"Platform count by cloud provider"`
			ByType          map[string]int `json:"by_type" doc:"Platform count by type"`
			ByRegion        map[string]int `json:"by_region" doc:"Platform count by region"`
		}{
			TotalPlatforms:  stats.TotalPlatforms,
			HealthyCount:    stats.HealthyCount,
			PendingCount:    stats.PendingCount,
			FailedCount:     stats.FailedCount,
			ByCloudProvider: stats.ByCloudProvider,
			ByType:          stats.ByType,
			ByRegion:        stats.ByRegion,
		},
	}, nil
}

// HandleGetCloudProviders handles GET /api/v1/cloud-providers
func (s *Server) HandleGetCloudProviders(ctx context.Context, input *struct{}) (*CloudProvidersResponse, error) {
	providers := models.GetCloudProviders()

	return &CloudProvidersResponse{
		Body: struct {
			Providers []models.CloudProviderConfig `json:"providers" doc:"List of supported cloud providers with their configurations"`
			Total     int                          `json:"total" example:"3" doc:"Total number of cloud providers"`
		}{
			Providers: providers,
			Total:     len(providers),
		},
	}, nil
}
