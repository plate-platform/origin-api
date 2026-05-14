package api

import (
	"os"
	"path/filepath"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humagin"
	"github.com/gin-gonic/gin"
	"github.com/plate-platform/origin-api/internal/config"
	"github.com/plate-platform/origin-api/internal/database"
	"github.com/plate-platform/origin-api/internal/services"
	"github.com/plate-platform/plate-auth-common/auth"
	"github.com/plate-platform/plate-auth-common/permissions"
)

type Server struct {
	config   *config.Config
	services *services.Manager
	db       *database.SupabaseClient
	router   *gin.Engine
	api      huma.API
}

func NewServer(cfg *config.Config, serviceManager *services.Manager, db *database.SupabaseClient) *Server {
	router := gin.Default()

	// CORS middleware
	router.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Authentication middleware
	if cfg.Auth.Enabled {
		authConfig := auth.Config{
			Enabled:    cfg.Auth.Enabled,
			Provider:   auth.ProviderType(cfg.Auth.Provider),
			JWKSURL:    cfg.Auth.JWKSURL,
			Issuer:     cfg.Auth.Issuer,
			Audience:   cfg.Auth.Audience,
			HMACSecret: cfg.Auth.HMACSecret,
			SkipVerify: cfg.Auth.SkipVerify,
			SkipPaths:  []string{"/health", "/metrics", "/api/v1/features"},
		}
		authMiddleware, err := auth.NewMiddleware(authConfig)
		if err != nil {
			panic("Failed to initialize auth middleware: " + err.Error())
		}
		router.Use(authMiddleware)

		// Initialize permissions system
		// Try loading from environment, then from file, then use defaults
		var permManager *permissions.PermissionManager
		var permErr error
		
		permManager, permErr = permissions.LoadFromEnv()
		if permErr != nil {
			// Try loading from file
			permFile := os.Getenv("PERMISSIONS_CONFIG_FILE")
			if permFile == "" {
				// Default locations
				possiblePaths := []string{
					"permissions.yaml",
					"/etc/plate/permissions.yaml",
					filepath.Join(os.Getenv("HOME"), ".plate", "permissions.yaml"),
				}
				for _, p := range possiblePaths {
					if _, err := os.Stat(p); err == nil {
						permFile = p
						break
					}
				}
			}
			if permFile != "" {
				permManager, permErr = permissions.LoadFromFile(permFile)
				if permErr != nil {
					// Log but don't fail - permissions will be empty
					gin.DefaultWriter.Write([]byte("Warning: Failed to load permissions config: " + permErr.Error() + "\n"))
					permManager = permissions.GetDefault()
				}
			} else {
				// Use default empty manager
				permManager = permissions.GetDefault()
			}
		}

		// Add permission middleware (extracts groups and computes permissions)
		router.Use(permissions.PermissionMiddleware(permManager))
	}

	// Create Huma API with OpenAPI configuration
	humaConfig := huma.DefaultConfig("Plate Infrastructure API", "1.0.0")
	humaConfig.Info.Description = "API for managing infrastructure platforms with GitOps automation"
	humaConfig.Info.Contact = &huma.Contact{
		Name:  "Plate Team",
		Email: "support@plate.dev",
	}
	humaConfig.Servers = []*huma.Server{
		{URL: "http://localhost:8081", Description: "Local development server"},
	}
	// Enable OpenAPI documentation endpoints
	// Huma automatically creates: /docs, /openapi.json, /openapi.yaml, /openapi-3.0.json, /openapi-3.0.yaml
	humaConfig.DocsPath = "/docs"
	humaConfig.OpenAPIPath = "/openapi"

	// Create Huma API with Gin adapter
	api := humagin.New(router, humaConfig)

	// Add redirect from /openapi to /openapi.json for convenience
	router.GET("/openapi", func(c *gin.Context) {
		c.Redirect(301, "/openapi.json")
	})

	server := &Server{
		config:   cfg,
		services: serviceManager,
		db:       db,
		router:   router,
		api:      api,
	}

	server.setupRoutes()
	return server
}

func (s *Server) Router() *gin.Engine {
	return s.router
}

func (s *Server) API() huma.API {
	return s.api
}

func (s *Server) setupRoutes() {
	// Register all Huma operations with OpenAPI documentation

	huma.Register(s.api, huma.Operation{
		OperationID: "get-features",
		Method:      "GET",
		Path:        "/api/v1/features",
		Summary:     "Get Features",
		Description: "Returns feature flags and tier information for this service",
		Tags:        []string{"Features"},
	}, s.HumaGetFeatures)

	// Health check
	huma.Register(s.api, huma.Operation{
		OperationID: "health-check",
		Method:      "GET",
		Path:        "/health",
		Summary:     "Health Check",
		Description: "Check if the service is healthy and running",
		Tags:        []string{"Health"},
	}, s.HandleHealthCheck)

	// === Platforms ===
	huma.Register(s.api, huma.Operation{
		OperationID: "list-platforms",
		Method:      "GET",
		Path:        "/api/v1/platforms",
		Summary:     "List Platforms",
		Description: "Get a list of all infrastructure platforms",
		Tags:        []string{"Platforms"},
	}, s.HandleListPlatforms)

	huma.Register(s.api, huma.Operation{
		OperationID: "create-platform",
		Method:      "POST",
		Path:        "/api/v1/platforms",
		Summary:     "Create Platform",
		Description: "Create a new infrastructure platform and push manifests to GitOps repository",
		Tags:        []string{"Platforms"},
	}, s.HandleCreatePlatform)

	huma.Register(s.api, huma.Operation{
		OperationID: "get-platform",
		Method:      "GET",
		Path:        "/api/v1/platforms/{id}",
		Summary:     "Get Platform",
		Description: "Get details of a specific platform by ID",
		Tags:        []string{"Platforms"},
	}, s.HandleGetPlatform)

	huma.Register(s.api, huma.Operation{
		OperationID: "update-platform",
		Method:      "PUT",
		Path:        "/api/v1/platforms/{id}",
		Summary:     "Update Platform",
		Description: "Update an existing platform configuration and push updated manifests to GitOps repository",
		Tags:        []string{"Platforms"},
	}, s.HandleUpdatePlatform)

	huma.Register(s.api, huma.Operation{
		OperationID: "delete-platform",
		Method:      "DELETE",
		Path:        "/api/v1/platforms/{id}",
		Summary:     "Delete Platform",
		Description: "Delete a platform and remove manifests from GitOps repository",
		Tags:        []string{"Platforms"},
	}, s.HandleDeletePlatform)

	// === Platform Status ===
	huma.Register(s.api, huma.Operation{
		OperationID: "get-platform-status",
		Method:      "GET",
		Path:        "/api/v1/platforms/{id}/status",
		Summary:     "Get Platform Status",
		Description: "Get the provisioning status and events for a platform by ID",
		Tags:        []string{"Platform Status"},
	}, s.HandleGetPlatformStatus)

	huma.Register(s.api, huma.Operation{
		OperationID: "get-platform-status-by-name",
		Method:      "GET",
		Path:        "/api/v1/platforms/name/{name}/status",
		Summary:     "Get Platform Status by Name",
		Description: "Get the provisioning status and events for a platform by name",
		Tags:        []string{"Platform Status"},
	}, s.HandleGetPlatformStatusByName)

	huma.Register(s.api, huma.Operation{
		OperationID: "list-platform-statuses",
		Method:      "GET",
		Path:        "/api/v1/platform-statuses",
		Summary:     "List Platform Statuses",
		Description: "Get status information for all platforms",
		Tags:        []string{"Platform Status"},
	}, s.HandleListPlatformStatuses)

	// === GitOps Settings ===
	huma.Register(s.api, huma.Operation{
		OperationID: "get-gitops-settings",
		Method:      "GET",
		Path:        "/api/v1/settings/gitops",
		Summary:     "Get GitOps Settings",
		Description: "Get the global GitOps configuration for the infrastructure service",
		Tags:        []string{"Settings"},
	}, s.HandleGetGitOpsSettings)

	huma.Register(s.api, huma.Operation{
		OperationID: "update-gitops-settings",
		Method:      "PUT",
		Path:        "/api/v1/settings/gitops",
		Summary:     "Update GitOps Settings",
		Description: "Update the global GitOps configuration (repository URL, branch, base path)",
		Tags:        []string{"Settings"},
	}, s.HandleUpdateGitOpsSettings)

	// === Stats ===
	huma.Register(s.api, huma.Operation{
		OperationID: "get-stats",
		Method:      "GET",
		Path:        "/api/v1/stats",
		Summary:     "Get Statistics",
		Description: "Get platform statistics including counts by cloud provider, type, and region",
		Tags:        []string{"Statistics"},
	}, s.HandleGetStats)

	// === Cloud Providers ===
	huma.Register(s.api, huma.Operation{
		OperationID: "get-cloud-providers",
		Method:      "GET",
		Path:        "/api/v1/cloud-providers",
		Summary:     "Get Cloud Providers",
		Description: "Get the list of supported cloud providers with their platform types and regions",
		Tags:        []string{"Cloud Providers"},
	}, s.HandleGetCloudProviders)

	// === Permissions ===
	// These endpoints are handled by the permissions middleware directly via Gin
	s.router.GET("/api/v1/permissions", permissions.PermissionsHandler())
	s.router.GET("/api/v1/permissions/can", permissions.CanHandler())
}
