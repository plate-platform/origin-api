package api

import "github.com/plate-platform/origin-api/internal/models"

// ===== Request/Response Types for Huma =====
// These types define the API schema and will automatically generate OpenAPI docs

// --- Generic Response Types ---

// MessageResponse is a generic response with a message
type MessageResponse struct {
	Body struct {
		Message string `json:"message" example:"Operation completed successfully" doc:"Human-readable message"`
	}
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Body struct {
		Error   string `json:"error" example:"Resource not found" doc:"Error message"`
		Details string `json:"details,omitempty" example:"Platform with ID 'xyz' does not exist" doc:"Additional error details"`
	}
}

// --- Platform Types ---

// ListPlatformsResponse is the response for GET /platforms
type ListPlatformsResponse struct {
	Body struct {
		Platforms []models.Platform `json:"platforms" doc:"List of platforms"`
		Total     int               `json:"total" example:"5" doc:"Total number of platforms"`
	}
}

// PlatformResponse is the response for single platform operations
type PlatformResponse struct {
	Body struct {
		Platform models.Platform `json:"platform" doc:"Platform details"`
		Message  string          `json:"message,omitempty" example:"Platform created successfully" doc:"Optional status message"`
	}
}

// GetPlatformRequest is the request for GET /platforms/:id
type GetPlatformRequest struct {
	ID string `path:"id" doc:"Platform ID" example:"platform-123"`
}

// CreatePlatformRequest wraps the model request for Huma
type CreatePlatformRequest struct {
	Body models.CreatePlatformRequest
}

// UpdatePlatformRequest wraps the model request for Huma
type UpdatePlatformRequest struct {
	ID   string `path:"id" doc:"Platform ID" example:"platform-123"`
	Body models.UpdatePlatformRequest
}

// DeletePlatformRequest is the request for DELETE /platforms/:id
type DeletePlatformRequest struct {
	ID string `path:"id" doc:"Platform ID" example:"platform-123"`
}

// --- Platform Status Types ---

// GetPlatformStatusRequest is the request for GET /platforms/:id/status
type GetPlatformStatusRequest struct {
	ID string `path:"id" doc:"Platform ID" example:"platform-123"`
}

// GetPlatformStatusByNameRequest is the request for GET /platforms/name/:name/status
type GetPlatformStatusByNameRequest struct {
	Name string `path:"name" doc:"Platform name" example:"my-platform"`
}

// PlatformStatusApiResponse is the response for platform status endpoints
type PlatformStatusApiResponse struct {
	Body models.PlatformStatusResponse
}

// ListPlatformStatusesResponse is the response for GET /platform-statuses
type ListPlatformStatusesResponse struct {
	Body struct {
		Statuses []models.PlatformStatus `json:"statuses" doc:"List of platform statuses"`
		Total    int                     `json:"total" example:"5" doc:"Total number of statuses"`
	}
}

// --- GitOps Settings Types ---

// GitOpsSettingsResponse is the response for GET /settings/gitops
type GitOpsSettingsResponse struct {
	Body models.GitOpsSettings
}

// UpdateGitOpsSettingsRequest wraps the model request for Huma
type UpdateGitOpsSettingsApiRequest struct {
	Body models.UpdateGitOpsSettingsRequest
}

// UpdateGitOpsSettingsResponse is the response for PUT /settings/gitops
type UpdateGitOpsSettingsResponse struct {
	Body struct {
		Settings models.GitOpsSettings `json:"settings" doc:"Updated GitOps settings"`
		Message  string                `json:"message" example:"GitOps settings updated successfully" doc:"Status message"`
	}
}

// --- Stats Types ---

// StatsResponse is the response for GET /stats
type StatsResponse struct {
	Body struct {
		TotalPlatforms  int            `json:"total_platforms" example:"10" doc:"Total number of platforms"`
		HealthyCount    int            `json:"healthy_count" example:"8" doc:"Number of healthy platforms"`
		PendingCount    int            `json:"pending_count" example:"1" doc:"Number of pending platforms"`
		FailedCount     int            `json:"failed_count" example:"1" doc:"Number of failed platforms"`
		ByCloudProvider map[string]int `json:"by_cloud_provider" doc:"Platform count by cloud provider"`
		ByType          map[string]int `json:"by_type" doc:"Platform count by type"`
		ByRegion        map[string]int `json:"by_region" doc:"Platform count by region"`
	}
}

// --- Cloud Providers Types ---

// CloudProvidersResponse is the response for GET /cloud-providers
type CloudProvidersResponse struct {
	Body struct {
		Providers []models.CloudProviderConfig `json:"providers" doc:"List of supported cloud providers with their configurations"`
		Total     int                          `json:"total" example:"3" doc:"Total number of cloud providers"`
	}
}

// --- Health Check ---

// HealthResponse is the response for GET /health
type HealthResponse struct {
	Body struct {
		Status string `json:"status" example:"healthy" doc:"Service health status"`
	}
}
