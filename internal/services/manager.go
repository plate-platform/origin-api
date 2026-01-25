package services

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/plate-platform/origin-api/internal/config"
	"github.com/plate-platform/origin-api/internal/database"
	"github.com/plate-platform/origin-api/internal/models"
	"gopkg.in/yaml.v3"
)

// Manager manages all services for infrastructure automation
type Manager struct {
	config            *config.Config
	gitService        *GitService
	crossplaneService *CrossplaneService
	db                *database.SupabaseClient

	// Global GitOps settings (stored in memory, replace with database in production)
	gitOpsSettings *models.GitOpsSettings

	// In-memory storage (replace with database in production)
	platforms map[string]*models.Platform
	mu        sync.RWMutex
}

// NewManager creates a new service manager
func NewManager(cfg *config.Config, db *database.SupabaseClient) *Manager {
	return &Manager{
		config:            cfg,
		gitService:        NewGitService(cfg),
		crossplaneService: NewCrossplaneService(),
		db:                db,
		platforms:         make(map[string]*models.Platform),
		gitOpsSettings: &models.GitOpsSettings{
			RepoURL:    cfg.GitOps.DefaultRepo,
			Branch:     cfg.GitOps.DefaultBranch,
			BasePath:   cfg.GitOps.BasePath,
			Configured: cfg.GitOps.DefaultRepo != "",
		},
	}
}

// Initialize initializes all services
func (m *Manager) Initialize() error {
	// Create work directory if it doesn't exist
	// Additional initialization can be added here
	return nil
}

// GetGitOpsSettings returns the current global GitOps settings
func (m *Manager) GetGitOpsSettings() *models.GitOpsSettings {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.gitOpsSettings
}

// UpdateGitOpsSettings updates the global GitOps settings
func (m *Manager) UpdateGitOpsSettings(req *models.UpdateGitOpsSettingsRequest) (*models.GitOpsSettings, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.gitOpsSettings.RepoURL = req.RepoURL
	if req.Branch != "" {
		m.gitOpsSettings.Branch = req.Branch
	} else {
		m.gitOpsSettings.Branch = "main"
	}
	if req.BasePath != "" {
		m.gitOpsSettings.BasePath = req.BasePath
	} else {
		m.gitOpsSettings.BasePath = "environments"
	}
	m.gitOpsSettings.Configured = true

	return m.gitOpsSettings, nil
}

// CreatePlatform creates a new platform and pushes manifests to GitOps repo
func (m *Manager) CreatePlatform(req *models.CreatePlatformRequest) (*models.Platform, error) {
	// Check if GitOps is configured
	if !m.gitOpsSettings.Configured || m.gitOpsSettings.RepoURL == "" {
		return nil, fmt.Errorf("GitOps settings not configured. Please configure GitOps settings first")
	}

	// Create platform model
	platform := &models.Platform{
		ID:            uuid.New().String(),
		Name:          req.Name,
		Description:   req.Description,
		Type:          req.Type,
		CloudProvider: req.CloudProvider,
		Region:        req.Region,
		VpcID:         req.VpcID,
		VpcCIDR:       req.VpcCIDR,
		Subnets:       req.Subnets,
		ClusterName:   req.ClusterName,
		K8sVersion:    req.K8sVersion,
		InstanceType:  req.InstanceType,
		MinNodes:      req.MinNodes,
		MaxNodes:      req.MaxNodes,
		Tags:          req.Tags,
		Envs:          req.Envs,
		Status:        "pending",
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	// Set defaults based on platform type
	if platform.Type == "" {
		platform.Type = models.AWSPlatformTypeEKS // Default to AWS EKS for backward compatibility
	}
	
	// Set defaults for Kubernetes-based platforms (EKS, AKS, GKE)
	isK8sPlatform := platform.Type == models.AWSPlatformTypeEKS || 
		platform.Type == models.AzurePlatformTypeAKS || 
		platform.Type == models.GCPPlatformTypeGKE
	
	if isK8sPlatform {
		if platform.K8sVersion == "" {
			platform.K8sVersion = "1.29"
		}
		if platform.InstanceType == "" {
			platform.InstanceType = "t3.large"
		}
		if platform.MinNodes == 0 {
			platform.MinNodes = 2
		}
		if platform.MaxNodes == 0 {
			platform.MaxNodes = 5
		}
	}

	// Create platform status tracking
	now := time.Now().UTC().Format(time.RFC3339)
	platformStatus := &models.PlatformStatus{
		PlatformName:      platform.Name,
		PlatformID:        platform.ID,
		OverallStatus:     models.StatusInProgress,
		GitOpsPushStatus:  models.GitOpsStatusPending,
		ArgoCDSyncStatus:  models.ArgoCDStatusPending,
		CrossplaneStatus:  models.CrossplaneStatusPending,
		ClusterStatus:     models.ClusterStatusPending,
		CloudProvider:     platform.CloudProvider,
		Region:            platform.Region,
		ClusterName:       platform.ClusterName,
		Envs:              platform.Envs,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	// Store status in database
	if err := m.db.CreatePlatformStatus(platformStatus); err != nil {
		// Log error but continue - status tracking is not critical
		fmt.Printf("Warning: Failed to create platform status: %v\n", err)
	}

	// Add initial event
	m.addStatusEvent(platform.Name, models.EventTypeGitOpsPush, "started", "Starting GitOps push to repository", "")

	// Use global GitOps settings
	gitOpsRepo := m.gitOpsSettings.RepoURL
	gitOpsBranch := m.gitOpsSettings.Branch
	gitOpsBasePath := m.gitOpsSettings.BasePath

	// Clone GitOps repository to a temp directory
	repoDir, err := m.gitService.CloneToTemp(gitOpsRepo, gitOpsBranch)
	if err != nil {
		platform.Status = "failed"
		m.storePlatform(platform)
		m.updatePlatformStatusField(platform.Name, "gitops_push_status", models.GitOpsStatusFailed)
		m.updatePlatformStatusField(platform.Name, "gitops_push_message", err.Error())
		m.updatePlatformStatusField(platform.Name, "overall_status", models.StatusFailed)
		m.addStatusEvent(platform.Name, models.EventTypeGitOpsPush, "failed", "Failed to clone GitOps repository", err.Error())
		return nil, fmt.Errorf("failed to clone GitOps repository: %w", err)
	}
	// Ensure cleanup after operation
	defer m.gitService.Cleanup(repoDir)

	// Generate platform path
	platformPath := filepath.Join(repoDir, gitOpsBasePath, platform.Name)

	// Generate Crossplane manifests
	createdFiles, err := m.crossplaneService.GeneratePlatformManifests(platform, platformPath)
	if err != nil {
		platform.Status = "failed"
		m.storePlatform(platform)
		m.updatePlatformStatusField(platform.Name, "gitops_push_status", models.GitOpsStatusFailed)
		m.updatePlatformStatusField(platform.Name, "gitops_push_message", err.Error())
		m.updatePlatformStatusField(platform.Name, "overall_status", models.StatusFailed)
		m.addStatusEvent(platform.Name, models.EventTypeGitOpsPush, "failed", "Failed to generate manifests", err.Error())
		return nil, fmt.Errorf("failed to generate manifests: %w", err)
	}

	// Commit and push changes
	commitMsg := fmt.Sprintf("feat: Add infrastructure platform %s\n\n- Type: %s\n- Cloud: %s\n- Region: %s",
		platform.Name, platform.Type, platform.CloudProvider, platform.Region)

	if err := m.gitService.CommitAndPush(repoDir, commitMsg, createdFiles); err != nil {
		platform.Status = "failed"
		m.storePlatform(platform)
		m.updatePlatformStatusField(platform.Name, "gitops_push_status", models.GitOpsStatusFailed)
		m.updatePlatformStatusField(platform.Name, "gitops_push_message", err.Error())
		m.updatePlatformStatusField(platform.Name, "overall_status", models.StatusFailed)
		m.addStatusEvent(platform.Name, models.EventTypeGitOpsPush, "failed", "Failed to push to GitOps repository", err.Error())
		return nil, fmt.Errorf("failed to push to GitOps repository: %w", err)
	}

	// GitOps push successful
	pushTime := time.Now().UTC().Format(time.RFC3339)
	m.updatePlatformStatusFields(platform.Name, map[string]interface{}{
		"gitops_push_status":  models.GitOpsStatusCompleted,
		"gitops_push_message": fmt.Sprintf("Successfully pushed %d files to %s", len(createdFiles), gitOpsRepo),
		"gitops_push_at":      pushTime,
		"argocd_sync_status":  models.ArgoCDStatusSyncing, // ArgoCD starts syncing
	})
	m.addStatusEvent(platform.Name, models.EventTypeGitOpsPush, "completed", 
		fmt.Sprintf("Successfully pushed manifests to GitOps repository (%d files)", len(createdFiles)), "")

	// ArgoCD sync event
	m.addStatusEvent(platform.Name, models.EventTypeArgoCDSync, "started", "ArgoCD detected changes, starting sync", "")

	// Store platform
	m.storePlatform(platform)

	// Simulate the rest of the pipeline in background
	// This runs when:
	// 1. fake_mode is explicitly enabled, OR
	// 2. ArgoCD is not configured (no server set)
	// In the future, when ArgoCD is configured, this will be replaced with real API polling
	if m.config.FakeMode.Enabled || m.config.ArgoCD.Server == "" {
		go m.simulateFakeProvisioningPipeline(platform.Name)
	}

	return platform, nil
}

// GetPlatform retrieves a platform by ID or name
func (m *Manager) GetPlatform(id string) (*models.Platform, error) {
	// First check in-memory (for recently created platforms)
	m.mu.RLock()
	platform, exists := m.platforms[id]
	m.mu.RUnlock()

	if exists {
		return platform, nil
	}

	// Read all platforms from Git and find by ID
	platforms, err := m.ListPlatformsFromGit()
	if err != nil {
		return nil, fmt.Errorf("platform not found: %s", id)
	}

	for _, p := range platforms {
		if p.ID == id || p.Name == id {
			return p, nil
		}
	}

	return nil, fmt.Errorf("platform not found: %s", id)
}

// PlatformStats contains platform statistics
type PlatformStats struct {
	TotalPlatforms       int            `json:"total_platforms"`
	HealthyCount         int            `json:"healthy_count"`
	PendingCount         int            `json:"pending_count"`
	FailedCount          int            `json:"failed_count"`
	ByCloudProvider      map[string]int `json:"by_cloud_provider"`
	ByType               map[string]int `json:"by_type"`
	ByRegion             map[string]int `json:"by_region"`
	EstimatedMonthlyCost string         `json:"estimated_monthly_cost"`
}

// GetStats returns platform statistics
func (m *Manager) GetStats() *PlatformStats {
	platforms := m.ListPlatforms()

	stats := &PlatformStats{
		TotalPlatforms:  len(platforms),
		ByCloudProvider: make(map[string]int),
		ByType:          make(map[string]int),
		ByRegion:        make(map[string]int),
	}

	for _, p := range platforms {
		// Count by status
		switch p.Status {
		case "healthy", "active", "ready":
			stats.HealthyCount++
		case "pending", "creating", "provisioning":
			stats.PendingCount++
		case "failed", "error":
			stats.FailedCount++
		default:
			stats.PendingCount++ // Unknown statuses count as pending
		}

		// Count by cloud provider
		if p.CloudProvider != "" {
			stats.ByCloudProvider[p.CloudProvider]++
		}

		// Count by type
		if p.Type != "" {
			stats.ByType[p.Type]++
		}

		// Count by region
		if p.Region != "" {
			stats.ByRegion[p.Region]++
		}
	}

	// Add cost estimation
	stats.EstimatedMonthlyCost = m.GetEstimatedMonthlyCost()

	return stats
}

// ListPlatforms returns all platforms (reads from Git as source of truth)
func (m *Manager) ListPlatforms() []*models.Platform {
	platforms, err := m.ListPlatformsFromGit()
	if err != nil {
		fmt.Printf("Warning: Failed to list platforms from Git: %v\n", err)
		// Fall back to in-memory
		m.mu.RLock()
		defer m.mu.RUnlock()
		result := make([]*models.Platform, 0, len(m.platforms))
		for _, p := range m.platforms {
			result = append(result, p)
		}
		return result
	}
	return platforms
}

// ListPlatformsFromGit reads platform configurations from the GitOps repository
func (m *Manager) ListPlatformsFromGit() ([]*models.Platform, error) {
	if !m.gitOpsSettings.Configured || m.gitOpsSettings.RepoURL == "" {
		return []*models.Platform{}, nil
	}

	// Clone GitOps repository to a temp directory
	repoDir, err := m.gitService.CloneToTemp(m.gitOpsSettings.RepoURL, m.gitOpsSettings.Branch)
	if err != nil {
		return nil, fmt.Errorf("failed to clone GitOps repository: %w", err)
	}
	defer m.gitService.Cleanup(repoDir)

	// Look for platform directories in the base path
	basePath := filepath.Join(repoDir, m.gitOpsSettings.BasePath)
	
	entries, err := os.ReadDir(basePath)
	if err != nil {
		if os.IsNotExist(err) {
			return []*models.Platform{}, nil
		}
		return nil, fmt.Errorf("failed to read platforms directory: %w", err)
	}

	var platforms []*models.Platform

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		platformName := entry.Name()
		platformDir := filepath.Join(basePath, platformName)

		// Read cluster.yaml to get platform configuration
		clusterFile := filepath.Join(platformDir, "cluster.yaml")
		platform, err := m.parsePlatformFromClusterYAML(clusterFile, platformName)
		if err != nil {
			fmt.Printf("Warning: Failed to parse platform %s: %v\n", platformName, err)
			continue
		}

		// Enrich with status from database
		if status, err := m.db.GetPlatformStatus(platformName); err == nil && status != nil {
			platform.ID = status.PlatformID
			platform.Envs = status.Envs
			switch status.OverallStatus {
			case models.StatusCompleted:
				platform.Status = "healthy"
			case models.StatusFailed:
				platform.Status = "failed"
			case models.StatusInProgress:
				platform.Status = "pending"
			default:
				platform.Status = "pending"
			}
			if createdAt, err := time.Parse(time.RFC3339, status.CreatedAt); err == nil {
				platform.CreatedAt = createdAt
			}
			if updatedAt, err := time.Parse(time.RFC3339, status.UpdatedAt); err == nil {
				platform.UpdatedAt = updatedAt
			}
		} else {
			// No status in DB - might be manually added to repo
			platform.ID = uuid.New().String()
			platform.Status = "unknown"
			platform.CreatedAt = time.Now()
			platform.UpdatedAt = time.Now()
		}

		platforms = append(platforms, platform)
	}

	return platforms, nil
}

// parsePlatformFromClusterYAML reads a cluster.yaml and extracts platform configuration
func (m *Manager) parsePlatformFromClusterYAML(filename, platformName string) (*models.Platform, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read cluster.yaml: %w", err)
	}

	var manifest map[string]interface{}
	if err := yaml.Unmarshal(data, &manifest); err != nil {
		return nil, fmt.Errorf("failed to parse cluster.yaml: %w", err)
	}

	platform := &models.Platform{
		Name:          platformName,
		CloudProvider: "aws", // Default to AWS for Crossplane EKS
	}

	// Extract metadata
	if metadata, ok := manifest["metadata"].(map[string]interface{}); ok {
		if name, ok := metadata["name"].(string); ok {
			platform.ClusterName = name
		}
	}

	// Extract spec.forProvider
	if spec, ok := manifest["spec"].(map[string]interface{}); ok {
		if forProvider, ok := spec["forProvider"].(map[string]interface{}); ok {
			if region, ok := forProvider["region"].(string); ok {
				platform.Region = region
			}
			if version, ok := forProvider["version"].(string); ok {
				platform.K8sVersion = version
			}
			if vpcConfig, ok := forProvider["resourcesVpcConfig"].(map[string]interface{}); ok {
				if vpcID, ok := vpcConfig["vpcId"].(string); ok {
					platform.VpcID = vpcID
				}
				// Parse subnets
				if subnetIds, ok := vpcConfig["subnetIds"].([]interface{}); ok {
					for _, id := range subnetIds {
						if subnetID, ok := id.(string); ok {
							platform.Subnets = append(platform.Subnets, models.Subnet{ID: subnetID})
						}
					}
				}
			}
		}
	}

	return platform, nil
}

// UpdatePlatform updates an existing platform
func (m *Manager) UpdatePlatform(id string, req *models.UpdatePlatformRequest) (*models.Platform, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	platform, exists := m.platforms[id]
	if !exists {
		return nil, fmt.Errorf("platform not found: %s", id)
	}

	// Update fields if provided
	if req.K8sVersion != "" {
		platform.K8sVersion = req.K8sVersion
	}
	if req.InstanceType != "" {
		platform.InstanceType = req.InstanceType
	}
	if req.MinNodes != nil {
		platform.MinNodes = *req.MinNodes
	}
	if req.MaxNodes != nil {
		platform.MaxNodes = *req.MaxNodes
	}
	if req.Status != "" {
		platform.Status = req.Status
	}

	platform.UpdatedAt = time.Now()

	// Use global GitOps settings
	gitOpsRepo := m.gitOpsSettings.RepoURL
	gitOpsBranch := m.gitOpsSettings.Branch
	gitOpsBasePath := m.gitOpsSettings.BasePath

	// Clone GitOps repository to a temp directory
	repoDir, err := m.gitService.CloneToTemp(gitOpsRepo, gitOpsBranch)
	if err != nil {
		return nil, fmt.Errorf("failed to clone GitOps repository: %w", err)
	}
	// Ensure cleanup after operation
	defer m.gitService.Cleanup(repoDir)

	platformPath := filepath.Join(repoDir, gitOpsBasePath, platform.Name)
	createdFiles, err := m.crossplaneService.GeneratePlatformManifests(platform, platformPath)
	if err != nil {
		return nil, fmt.Errorf("failed to generate manifests: %w", err)
	}

	commitMsg := fmt.Sprintf("chore: Update infrastructure platform %s", platform.Name)
	if err := m.gitService.CommitAndPush(repoDir, commitMsg, createdFiles); err != nil {
		return nil, fmt.Errorf("failed to push to GitOps repository: %w", err)
	}

	return platform, nil
}

// DeletePlatform deletes a platform and removes manifests from GitOps repo
func (m *Manager) DeletePlatform(id string) error {
	m.mu.Lock()
	platform, exists := m.platforms[id]
	
	var platformName string
	if exists {
		// Mark as deleting
		platform.Status = "deleting"
		platform.UpdatedAt = time.Now()
		platformName = platform.Name
	}
	m.mu.Unlock()

	// If platform not in memory, try to get name from database status
	if !exists {
		// Try to look up by ID in database
		statuses, err := m.db.ListPlatformStatuses()
		if err == nil {
			for _, status := range statuses {
				if status.PlatformID == id {
					platformName = status.PlatformName
					break
				}
			}
		}
		
		if platformName == "" {
			return fmt.Errorf("platform not found: %s", id)
		}
	}

	// Use global GitOps settings
	gitOpsRepo := m.gitOpsSettings.RepoURL
	gitOpsBranch := m.gitOpsSettings.Branch
	gitOpsBasePath := m.gitOpsSettings.BasePath

	// Clone GitOps repository to a temp directory
	repoDir, err := m.gitService.CloneToTemp(gitOpsRepo, gitOpsBranch)
	if err != nil {
		return fmt.Errorf("failed to clone GitOps repository: %w", err)
	}
	// Ensure cleanup after operation
	defer m.gitService.Cleanup(repoDir)

	// Delete platform directory
	platformPath := filepath.Join(gitOpsBasePath, platformName)
	commitMsg := fmt.Sprintf("chore: Remove infrastructure platform %s", platformName)

	if err := m.gitService.DeleteFile(repoDir, platformPath, commitMsg); err != nil {
		// Log but continue - maybe it was already deleted from repo
		fmt.Printf("Warning: Failed to delete from GitOps repository: %v\n", err)
	}

	// Delete from database
	if err := m.db.DeletePlatformStatus(platformName); err != nil {
		fmt.Printf("Warning: Failed to delete platform status from database: %v\n", err)
	}

	// Remove from in-memory storage
	m.mu.Lock()
	delete(m.platforms, id)
	m.mu.Unlock()

	return nil
}

// storePlatform stores a platform in memory
func (m *Manager) storePlatform(platform *models.Platform) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.platforms[platform.ID] = platform
}

// ===== Cost Estimation Service =====
// TODO: Integrate with AWS Cost Explorer, Azure Cost Management, etc.
// For now, returns mock data based on platform configurations

// CostEstimate represents a cost breakdown
type CostEstimate struct {
	TotalMonthly     float64            `json:"total_monthly"`
	Currency         string             `json:"currency"`
	BreakdownByType  map[string]float64 `json:"breakdown_by_type"`  // e.g., "compute": 1500, "storage": 200
	BreakdownByCloud map[string]float64 `json:"breakdown_by_cloud"` // e.g., "aws": 2000, "azure": 500
	LastUpdated      string             `json:"last_updated"`
	IsEstimate       bool               `json:"is_estimate"` // true = mock/estimated, false = real API data
}

// GetEstimatedMonthlyCost returns a formatted cost estimate string
// TODO: Replace mock implementation with real cloud cost API integration
func (m *Manager) GetEstimatedMonthlyCost() string {
	if len(m.platforms) == 0 {
		return "$0"
	}
	
	// Mock cost calculation based on platform configurations
	// In production, this would call AWS Cost Explorer, Azure Cost Management, etc.
	var totalMinCost, totalMaxCost float64
	
	for _, platform := range m.platforms {
		// Base cost per platform (control plane, networking, etc.)
		baseCost := 150.0 // ~$150/month for EKS control plane
		
		// Node costs based on instance type (mock pricing)
		nodeBaseCost := m.getInstanceTypeCost(platform.InstanceType)
		minNodeCost := float64(platform.MinNodes) * nodeBaseCost
		maxNodeCost := float64(platform.MaxNodes) * nodeBaseCost
		
		// Cloud-specific adjustments
		cloudMultiplier := m.getCloudCostMultiplier(platform.CloudProvider)
		
		totalMinCost += (baseCost + minNodeCost) * cloudMultiplier
		totalMaxCost += (baseCost + maxNodeCost) * cloudMultiplier
	}
	
	// Format as range
	if totalMinCost == totalMaxCost {
		return fmt.Sprintf("$%.0f", totalMinCost)
	}
	return fmt.Sprintf("$%.0f - $%.0f", totalMinCost, totalMaxCost)
}

// GetDetailedCostEstimate returns a detailed cost breakdown
// TODO: Implement with real cloud cost APIs
func (m *Manager) GetDetailedCostEstimate() *CostEstimate {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	estimate := &CostEstimate{
		Currency:         "USD",
		BreakdownByType:  make(map[string]float64),
		BreakdownByCloud: make(map[string]float64),
		LastUpdated:      time.Now().Format(time.RFC3339),
		IsEstimate:       true, // Mark as estimate until real API integration
	}
	
	var computeCost, controlPlaneCost float64
	
	for _, platform := range m.platforms {
		cloud := platform.CloudProvider
		
		// Control plane cost
		cpCost := 150.0 // EKS/AKS control plane
		controlPlaneCost += cpCost
		
		// Compute cost (average of min/max)
		nodeBaseCost := m.getInstanceTypeCost(platform.InstanceType)
		avgNodes := float64(platform.MinNodes+platform.MaxNodes) / 2
		nodeCost := avgNodes * nodeBaseCost
		computeCost += nodeCost
		
		// Cloud-specific costs
		cloudMultiplier := m.getCloudCostMultiplier(cloud)
		cloudCost := (cpCost + nodeCost) * cloudMultiplier
		estimate.BreakdownByCloud[cloud] += cloudCost
	}
	
	estimate.BreakdownByType["compute"] = computeCost
	estimate.BreakdownByType["control_plane"] = controlPlaneCost
	estimate.TotalMonthly = computeCost + controlPlaneCost
	
	return estimate
}

// getInstanceTypeCost returns mock monthly cost for an instance type
// TODO: Replace with real pricing API data
func (m *Manager) getInstanceTypeCost(instanceType string) float64 {
	// Mock pricing (approximate monthly cost for on-demand in us-east-1)
	pricing := map[string]float64{
		// AWS
		"t3.micro":    8,
		"t3.small":    15,
		"t3.medium":   30,
		"t3.large":    60,
		"t3.xlarge":   120,
		"m5.large":    70,
		"m5.xlarge":   140,
		"m5.2xlarge":  280,
		"m6i.large":   75,
		"m6i.xlarge":  150,
		"c5.large":    62,
		"c5.xlarge":   124,
		"r5.large":    91,
		"r5.xlarge":   182,
		// Azure (Standard_D series)
		"Standard_D2s_v3":  70,
		"Standard_D4s_v3":  140,
		"Standard_D8s_v3":  280,
		"Standard_D2_v4":   72,
		"Standard_D4_v4":   144,
	}
	
	if cost, ok := pricing[instanceType]; ok {
		return cost
	}
	return 100 // Default fallback
}

// getCloudCostMultiplier returns a cost adjustment factor by cloud provider
// TODO: Replace with real regional pricing differences
func (m *Manager) getCloudCostMultiplier(cloudProvider string) float64 {
	// Slight variations by cloud (mock)
	switch cloudProvider {
	case "azure":
		return 0.95 // Azure often slightly cheaper
	case "gcp":
		return 0.92 // GCP often has good pricing
	default:
		return 1.0 // AWS baseline
	}
}

// ===== Platform Status Methods =====

// GetPlatformByName retrieves a platform by name
func (m *Manager) GetPlatformByName(name string) *models.Platform {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, platform := range m.platforms {
		if platform.Name == name {
			return platform
		}
	}
	return nil
}

// GetPlatformStatus retrieves the status and events for a platform
func (m *Manager) GetPlatformStatus(platformName string) (*models.PlatformStatus, []models.PlatformStatusEvent, error) {
	status, err := m.db.GetPlatformStatus(platformName)
	if err != nil {
		return nil, nil, err
	}

	events, err := m.db.GetPlatformStatusEvents(platformName)
	if err != nil {
		return status, nil, err
	}

	return status, events, nil
}

// ListPlatformStatuses retrieves all platform statuses
func (m *Manager) ListPlatformStatuses() ([]models.PlatformStatus, error) {
	return m.db.ListPlatformStatuses()
}

// GetMockPlatformStatus returns a mock status for platforms without database tracking
func (m *Manager) GetMockPlatformStatus(platform *models.Platform) *models.PlatformStatus {
	now := time.Now().UTC().Format(time.RFC3339)
	
	// Determine status based on platform status
	var overallStatus, gitopsStatus, argocdStatus, crossplaneStatus, clusterStatus string
	
	switch platform.Status {
	case "healthy":
		overallStatus = models.StatusCompleted
		gitopsStatus = models.GitOpsStatusCompleted
		argocdStatus = models.ArgoCDStatusSynced
		crossplaneStatus = models.CrossplaneStatusReady
		clusterStatus = models.ClusterStatusActive
	case "pending":
		overallStatus = models.StatusInProgress
		gitopsStatus = models.GitOpsStatusCompleted
		argocdStatus = models.ArgoCDStatusSyncing
		crossplaneStatus = models.CrossplaneStatusProvisioning
		clusterStatus = models.ClusterStatusCreating
	case "failed":
		overallStatus = models.StatusFailed
		gitopsStatus = models.GitOpsStatusCompleted
		argocdStatus = models.ArgoCDStatusFailed
		crossplaneStatus = models.CrossplaneStatusFailed
		clusterStatus = models.ClusterStatusFailed
	default:
		overallStatus = models.StatusPending
		gitopsStatus = models.GitOpsStatusCompleted
		argocdStatus = models.ArgoCDStatusPending
		crossplaneStatus = models.CrossplaneStatusPending
		clusterStatus = models.ClusterStatusPending
	}

	createdAt := platform.CreatedAt.UTC().Format(time.RFC3339)
	
	return &models.PlatformStatus{
		PlatformName:      platform.Name,
		PlatformID:        platform.ID,
		OverallStatus:     overallStatus,
		GitOpsPushStatus:  gitopsStatus,
		GitOpsPushMessage: "Manifests pushed to GitOps repository",
		GitOpsPushAt:      &createdAt,
		ArgoCDSyncStatus:  argocdStatus,
		ArgoCDSyncMessage: "ArgoCD application syncing",
		ArgoCDAppName:     fmt.Sprintf("%s-platform", platform.Name),
		CrossplaneStatus:  crossplaneStatus,
		CrossplaneMessage: "Crossplane resources being provisioned",
		ClusterStatus:     clusterStatus,
		ClusterMessage:    "EKS cluster provisioning in progress",
		CloudProvider:     platform.CloudProvider,
		Region:            platform.Region,
		ClusterName:       platform.ClusterName,
		Envs:              platform.Envs,
		CreatedAt:         createdAt,
		UpdatedAt:         now,
	}
}

// GetMockPlatformEvents returns mock events for platforms without database tracking
func (m *Manager) GetMockPlatformEvents(platformName string) []models.PlatformStatusEvent {
	now := time.Now()
	events := []models.PlatformStatusEvent{
		{
			PlatformName: platformName,
			EventType:    models.EventTypeGitOpsPush,
			Status:       "started",
			Message:      "Starting GitOps push to repository",
			CreatedAt:    now.Add(-5 * time.Minute).UTC().Format(time.RFC3339),
		},
		{
			PlatformName: platformName,
			EventType:    models.EventTypeGitOpsPush,
			Status:       "completed",
			Message:      "Successfully pushed manifests to GitOps repository",
			CreatedAt:    now.Add(-4 * time.Minute).UTC().Format(time.RFC3339),
		},
		{
			PlatformName: platformName,
			EventType:    models.EventTypeArgoCDSync,
			Status:       "started",
			Message:      "ArgoCD detected changes, starting sync",
			CreatedAt:    now.Add(-3 * time.Minute).UTC().Format(time.RFC3339),
		},
		{
			PlatformName: platformName,
			EventType:    models.EventTypeCrossplaneUpdate,
			Status:       "started",
			Message:      "Crossplane starting resource provisioning",
			CreatedAt:    now.Add(-2 * time.Minute).UTC().Format(time.RFC3339),
		},
		{
			PlatformName: platformName,
			EventType:    models.EventTypeClusterStatus,
			Status:       "started",
			Message:      "EKS cluster creation initiated",
			CreatedAt:    now.Add(-1 * time.Minute).UTC().Format(time.RFC3339),
		},
	}
	return events
}

// Helper methods for updating status

func (m *Manager) updatePlatformStatusField(platformName string, field string, value interface{}) {
	updates := map[string]interface{}{field: value}
	if err := m.db.UpdatePlatformStatus(platformName, updates); err != nil {
		fmt.Printf("Warning: Failed to update platform status field %s: %v\n", field, err)
	}
}

func (m *Manager) updatePlatformStatusFields(platformName string, updates map[string]interface{}) {
	if err := m.db.UpdatePlatformStatus(platformName, updates); err != nil {
		fmt.Printf("Warning: Failed to update platform status: %v\n", err)
	}
}

func (m *Manager) addStatusEvent(platformName, eventType, status, message, details string) {
	event := &models.PlatformStatusEvent{
		PlatformName: platformName,
		EventType:    eventType,
		Status:       status,
		Message:      message,
		Details:      details,
		CreatedAt:    time.Now().UTC().Format(time.RFC3339),
	}
	if err := m.db.AddPlatformStatusEvent(event); err != nil {
		fmt.Printf("Warning: Failed to add platform status event: %v\n", err)
	}
}

// simulateFakeProvisioningPipeline simulates the provisioning pipeline with delays
// This runs in a background goroutine when:
// - fake_mode is enabled, OR
// - ArgoCD/Crossplane are not configured (temporary simulation)
func (m *Manager) simulateFakeProvisioningPipeline(platformName string) {
	delay := time.Duration(m.config.FakeMode.StepDelaySeconds) * time.Second
	if delay == 0 {
		delay = 5 * time.Second // Default 5 seconds
	}

	fmt.Printf("[Simulation] Starting simulated provisioning for platform: %s (delay: %v per step)\n", platformName, delay)

	// Step 1: ArgoCD Sync (already marked as syncing)
	time.Sleep(delay)
	syncTime := time.Now().UTC().Format(time.RFC3339)
	m.updatePlatformStatusFields(platformName, map[string]interface{}{
		"argocd_sync_status":  models.ArgoCDStatusSynced,
		"argocd_sync_message": "Application synced successfully",
		"argocd_sync_at":      syncTime,
		"argocd_app_name":     fmt.Sprintf("platform-%s", platformName),
		"crossplane_status":   models.CrossplaneStatusProvisioning,
	})
	m.addStatusEvent(platformName, models.EventTypeArgoCDSync, "completed", "ArgoCD sync completed successfully", "")
	m.addStatusEvent(platformName, models.EventTypeCrossplaneUpdate, "started", "Crossplane starting resource provisioning", "")
	fmt.Printf("[Simulation] %s: ArgoCD sync completed\n", platformName)

	// Step 2: Crossplane provisioning
	time.Sleep(delay)
	crossplaneTime := time.Now().UTC().Format(time.RFC3339)
	m.updatePlatformStatusFields(platformName, map[string]interface{}{
		"crossplane_status":   models.CrossplaneStatusReady,
		"crossplane_message":  "All Crossplane resources are ready",
		"crossplane_ready_at": crossplaneTime,
		"cluster_status":      models.ClusterStatusCreating,
	})
	m.addStatusEvent(platformName, models.EventTypeCrossplaneUpdate, "completed", "Crossplane resources provisioned successfully", "")
	m.addStatusEvent(platformName, models.EventTypeClusterStatus, "started", "EKS cluster creation in progress", "")
	fmt.Printf("[Simulation] %s: Crossplane provisioning completed\n", platformName)

	// Step 3: EKS Cluster creation
	time.Sleep(delay)
	clusterTime := time.Now().UTC().Format(time.RFC3339)
	m.updatePlatformStatusFields(platformName, map[string]interface{}{
		"cluster_status":    models.ClusterStatusActive,
		"cluster_message":   "EKS cluster is active and ready",
		"cluster_endpoint":  fmt.Sprintf("https://%s.eks.amazonaws.com", platformName),
		"cluster_ready_at":  clusterTime,
		"overall_status":    models.StatusCompleted,
		"completed_at":      clusterTime,
	})
	m.addStatusEvent(platformName, models.EventTypeClusterStatus, "completed", "EKS cluster is now active and ready for workloads", fmt.Sprintf("Endpoint: https://%s.eks.amazonaws.com", platformName))

	// Update the in-memory platform status
	m.mu.Lock()
	for _, p := range m.platforms {
		if p.Name == platformName {
			p.Status = "healthy"
			p.UpdatedAt = time.Now()
			break
		}
	}
	m.mu.Unlock()

	fmt.Printf("[Simulation] %s: Platform provisioning completed successfully!\n", platformName)
}
