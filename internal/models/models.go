package models

import "time"

// Cloud provider constants
const (
	CloudProviderAWS   = "aws"
	CloudProviderAzure = "azure"
	CloudProviderGCP   = "gcp"
)

// AWS Platform types
const (
	AWSPlatformTypeEKS    = "aws-eks"    // Amazon EKS Cluster
	AWSPlatformTypeEC2    = "aws-ec2"    // EC2 Instances
	AWSPlatformTypeECS    = "aws-ecs"    // ECS Cluster
	AWSPlatformTypeLambda = "aws-lambda" // Lambda Functions
	AWSPlatformTypeRDS    = "aws-rds"    // RDS Database
	AWSPlatformTypeS3     = "aws-s3"     // S3 + CloudFront (Static hosting)
)

// Azure Platform types (Coming Soon)
const (
	AzurePlatformTypeAKS = "azure-aks" // Azure AKS Cluster
	AzurePlatformTypeVM  = "azure-vm"  // Azure Virtual Machines
	AzurePlatformTypeACA = "azure-aca" // Azure Container Apps
)

// GCP Platform types (Coming Soon)
const (
	GCPPlatformTypeGKE = "gcp-gke" // Google GKE Cluster
	GCPPlatformTypeGCE = "gcp-gce" // Google Compute Engine
	GCPPlatformTypeRun = "gcp-run" // Cloud Run
)

// Platform represents an infrastructure platform stack
// A platform can be any type of infrastructure based on the cloud provider
type Platform struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	Description   string    `json:"description,omitempty"`
	Type          string    `json:"type"`           // e.g., aws-eks, aws-ec2, aws-ecs
	CloudProvider string    `json:"cloud_provider"` // aws, azure, gcp
	Region        string    `json:"region"`
	
	// Network configuration (optional based on type)
	VpcID         string    `json:"vpc_id,omitempty"`
	VpcCIDR       string    `json:"vpc_cidr,omitempty"`
	Subnets       []Subnet  `json:"subnets,omitempty"`
	
	// Kubernetes-specific fields (for EKS, AKS, GKE)
	ClusterName   string    `json:"cluster_name,omitempty"`
	K8sVersion    string    `json:"k8s_version,omitempty"`
	
	// Compute configuration (for EKS node groups, EC2, ECS)
	InstanceType  string    `json:"instance_type,omitempty"`
	MinNodes      int       `json:"min_nodes,omitempty"`
	MaxNodes      int       `json:"max_nodes,omitempty"`
	
	// Metadata
	Tags          []Tag     `json:"tags,omitempty"`
	Envs          []string  `json:"envs,omitempty"` // Environment names like DEV, QA, PROD
	Status        string    `json:"status"`         // pending, healthy, failed, deleting
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// PlatformType represents a platform type option for a cloud provider
type PlatformType struct {
	ID          string `json:"id"`           // e.g., aws-eks
	Name        string `json:"name"`         // e.g., Amazon EKS
	Description string `json:"description"`  // Short description
	Icon        string `json:"icon"`         // Icon identifier
	Enabled     bool   `json:"enabled"`      // Whether this type is available
	ComingSoon  bool   `json:"coming_soon"`  // Whether this is coming soon
}

// CloudProviderConfig represents a cloud provider with its available platform types
type CloudProviderConfig struct {
	ID            string         `json:"id"`             // aws, azure, gcp
	Name          string         `json:"name"`           // Display name
	ShortName     string         `json:"short_name"`     // Short name for badges
	Enabled       bool           `json:"enabled"`        // Whether provider is available
	ComingSoon    bool           `json:"coming_soon"`    // Whether coming soon
	BadgeColor    string         `json:"badge_color"`    // Color for UI badges
	PlatformTypes []PlatformType `json:"platform_types"` // Available platform types
	Regions       []Region       `json:"regions"`        // Available regions
}

// Region represents a cloud region
type Region struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// GetCloudProviders returns the list of supported cloud providers with their platform types
func GetCloudProviders() []CloudProviderConfig {
	return []CloudProviderConfig{
		{
			ID:         CloudProviderAWS,
			Name:       "AWS (Amazon Web Services)",
			ShortName:  "AWS",
			Enabled:    true,
			ComingSoon: false,
			BadgeColor: "orange",
			PlatformTypes: []PlatformType{
				{ID: AWSPlatformTypeEKS, Name: "Amazon EKS", Description: "Managed Kubernetes cluster", Icon: "kubernetes", Enabled: true, ComingSoon: false},
				{ID: AWSPlatformTypeEC2, Name: "Amazon EC2", Description: "Virtual machines", Icon: "server", Enabled: false, ComingSoon: true},
				{ID: AWSPlatformTypeECS, Name: "Amazon ECS", Description: "Container orchestration", Icon: "container", Enabled: false, ComingSoon: true},
				{ID: AWSPlatformTypeLambda, Name: "AWS Lambda", Description: "Serverless functions", Icon: "function", Enabled: false, ComingSoon: true},
				{ID: AWSPlatformTypeRDS, Name: "Amazon RDS", Description: "Managed databases", Icon: "database", Enabled: false, ComingSoon: true},
				{ID: AWSPlatformTypeS3, Name: "S3 + CloudFront", Description: "Static website hosting", Icon: "globe", Enabled: false, ComingSoon: true},
			},
			Regions: []Region{
				{Value: "us-east-1", Label: "US East (N. Virginia)"},
				{Value: "us-east-2", Label: "US East (Ohio)"},
				{Value: "us-west-1", Label: "US West (N. California)"},
				{Value: "us-west-2", Label: "US West (Oregon)"},
				{Value: "eu-west-1", Label: "EU (Ireland)"},
				{Value: "eu-west-2", Label: "EU (London)"},
				{Value: "eu-central-1", Label: "EU (Frankfurt)"},
				{Value: "ap-southeast-1", Label: "Asia Pacific (Singapore)"},
				{Value: "ap-southeast-2", Label: "Asia Pacific (Sydney)"},
				{Value: "ap-northeast-1", Label: "Asia Pacific (Tokyo)"},
			},
		},
		{
			ID:         CloudProviderAzure,
			Name:       "Azure (Microsoft Azure)",
			ShortName:  "AZ",
			Enabled:    false,
			ComingSoon: true,
			BadgeColor: "blue",
			PlatformTypes: []PlatformType{
				{ID: AzurePlatformTypeAKS, Name: "Azure AKS", Description: "Managed Kubernetes cluster", Icon: "kubernetes", Enabled: false, ComingSoon: true},
				{ID: AzurePlatformTypeVM, Name: "Azure VMs", Description: "Virtual machines", Icon: "server", Enabled: false, ComingSoon: true},
				{ID: AzurePlatformTypeACA, Name: "Container Apps", Description: "Serverless containers", Icon: "container", Enabled: false, ComingSoon: true},
			},
			Regions: []Region{
				{Value: "eastus", Label: "East US"},
				{Value: "eastus2", Label: "East US 2"},
				{Value: "westus", Label: "West US"},
				{Value: "westus2", Label: "West US 2"},
				{Value: "westeurope", Label: "West Europe"},
				{Value: "northeurope", Label: "North Europe"},
			},
		},
		{
			ID:         CloudProviderGCP,
			Name:       "GCP (Google Cloud Platform)",
			ShortName:  "GCP",
			Enabled:    false,
			ComingSoon: true,
			BadgeColor: "red",
			PlatformTypes: []PlatformType{
				{ID: GCPPlatformTypeGKE, Name: "Google GKE", Description: "Managed Kubernetes cluster", Icon: "kubernetes", Enabled: false, ComingSoon: true},
				{ID: GCPPlatformTypeGCE, Name: "Compute Engine", Description: "Virtual machines", Icon: "server", Enabled: false, ComingSoon: true},
				{ID: GCPPlatformTypeRun, Name: "Cloud Run", Description: "Serverless containers", Icon: "container", Enabled: false, ComingSoon: true},
			},
			Regions: []Region{
				{Value: "us-central1", Label: "US Central (Iowa)"},
				{Value: "us-east1", Label: "US East (South Carolina)"},
				{Value: "us-west1", Label: "US West (Oregon)"},
				{Value: "europe-west1", Label: "Europe West (Belgium)"},
				{Value: "asia-east1", Label: "Asia East (Taiwan)"},
			},
		},
	}
}

// GitOpsSettings represents the global GitOps configuration
type GitOpsSettings struct {
	RepoURL   string `json:"repo_url"`
	Branch    string `json:"branch"`
	BasePath  string `json:"base_path"`
	Configured bool   `json:"configured"`
}

// Subnet represents a network subnet configuration
type Subnet struct {
	ID   string `json:"id"`
	CIDR string `json:"cidr"`
	Type string `json:"type"` // private, public
	AZ   string `json:"az,omitempty"`
}

// Tag represents a key-value tag for resources
type Tag struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// CreatePlatformRequest represents the request body for creating a platform
type CreatePlatformRequest struct {
	Name          string   `json:"name" binding:"required"`
	Description   string   `json:"description"`
	Type          string   `json:"type" binding:"required"`          // e.g., aws-eks, aws-ec2
	CloudProvider string   `json:"cloud_provider" binding:"required"`
	Region        string   `json:"region" binding:"required"`
	
	// Network configuration (optional based on type)
	VpcID         string   `json:"vpc_id"`
	VpcCIDR       string   `json:"vpc_cidr"`
	Subnets       []Subnet `json:"subnets"`
	
	// Kubernetes-specific (for EKS, AKS, GKE)
	ClusterName   string   `json:"cluster_name"`
	K8sVersion    string   `json:"k8s_version"`
	
	// Compute configuration
	InstanceType  string   `json:"instance_type"`
	MinNodes      int      `json:"min_nodes"`
	MaxNodes      int      `json:"max_nodes"`
	
	// Metadata
	Tags          []Tag    `json:"tags"`
	Envs          []string `json:"envs"`
}

// UpdateGitOpsSettingsRequest represents the request to update global GitOps settings
type UpdateGitOpsSettingsRequest struct {
	RepoURL  string `json:"repo_url" binding:"required"`
	Branch   string `json:"branch"`
	BasePath string `json:"base_path"`
}

// UpdatePlatformRequest represents the request body for updating a platform
type UpdatePlatformRequest struct {
	K8sVersion   string `json:"k8s_version,omitempty"`
	InstanceType string `json:"instance_type,omitempty"`
	MinNodes     *int   `json:"min_nodes,omitempty"`
	MaxNodes     *int   `json:"max_nodes,omitempty"`
	Status       string `json:"status,omitempty"`
}

// CrossplaneManifest represents the structure for Crossplane YAML generation
type CrossplaneManifest struct {
	APIVersion string                 `yaml:"apiVersion"`
	Kind       string                 `yaml:"kind"`
	Metadata   ManifestMetadata       `yaml:"metadata"`
	Spec       map[string]interface{} `yaml:"spec"`
}

// ManifestMetadata represents Kubernetes metadata
type ManifestMetadata struct {
	Name        string            `yaml:"name"`
	Namespace   string            `yaml:"namespace,omitempty"`
	Labels      map[string]string `yaml:"labels,omitempty"`
	Annotations map[string]string `yaml:"annotations,omitempty"`
}

// EKSClusterSpec represents the EKS cluster specification for Crossplane
type EKSClusterSpec struct {
	ForProvider EKSClusterForProvider `yaml:"forProvider"`
}

type EKSClusterForProvider struct {
	Region          string   `yaml:"region"`
	Version         string   `yaml:"version"`
	RoleArn         string   `yaml:"roleArn,omitempty"`
	VpcConfig       VpcConfig `yaml:"vpcConfig"`
}

type VpcConfig struct {
	SubnetIds        []string `yaml:"subnetIds"`
	SecurityGroupIds []string `yaml:"securityGroupIds,omitempty"`
	VpcId            string   `yaml:"vpcId"`
}

// NodeGroupSpec represents the EKS node group specification for Crossplane
type NodeGroupSpec struct {
	ForProvider NodeGroupForProvider `yaml:"forProvider"`
}

type NodeGroupForProvider struct {
	ClusterName   string        `yaml:"clusterName"`
	NodeRoleArn   string        `yaml:"nodeRoleArn,omitempty"`
	SubnetIds     []string      `yaml:"subnetIds"`
	ScalingConfig ScalingConfig `yaml:"scalingConfig"`
	InstanceTypes []string      `yaml:"instanceTypes"`
	Region        string        `yaml:"region"`
}

type ScalingConfig struct {
	DesiredSize int `yaml:"desiredSize"`
	MaxSize     int `yaml:"maxSize"`
	MinSize     int `yaml:"minSize"`
}

// ===== Platform Status Tracking Models =====

// PlatformStatus tracks the overall status of a platform creation/update
type PlatformStatus struct {
	ID                  string    `json:"id,omitempty"`
	PlatformName        string    `json:"platform_name"`
	PlatformID          string    `json:"platform_id"`
	OverallStatus       string    `json:"overall_status"`       // pending, in_progress, completed, failed
	CreatedBy           string    `json:"created_by,omitempty"` // User who created the platform
	
	// Stage statuses
	GitOpsPushStatus    string    `json:"gitops_push_status"`    // pending, in_progress, completed, failed
	GitOpsPushMessage   string    `json:"gitops_push_message,omitempty"`
	GitOpsPushAt        *string   `json:"gitops_push_at,omitempty"`
	
	ArgoCDSyncStatus    string    `json:"argocd_sync_status"`    // pending, in_progress, synced, failed, unknown
	ArgoCDSyncMessage   string    `json:"argocd_sync_message,omitempty"`
	ArgoCDSyncAt        *string   `json:"argocd_sync_at,omitempty"`
	ArgoCDAppName       string    `json:"argocd_app_name,omitempty"`
	
	CrossplaneStatus    string    `json:"crossplane_status"`     // pending, provisioning, ready, failed
	CrossplaneMessage   string    `json:"crossplane_message,omitempty"`
	CrossplaneReadyAt   *string   `json:"crossplane_ready_at,omitempty"`
	
	ClusterStatus       string    `json:"cluster_status"`        // pending, creating, active, failed
	ClusterMessage      string    `json:"cluster_message,omitempty"`
	ClusterEndpoint     string    `json:"cluster_endpoint,omitempty"`
	ClusterReadyAt      *string   `json:"cluster_ready_at,omitempty"`
	
	// Platform configuration snapshot
	CloudProvider       string    `json:"cloud_provider"`
	Region              string    `json:"region"`
	ClusterName         string    `json:"cluster_name"`
	Envs                []string  `json:"envs,omitempty"`
	
	// Timestamps
	CreatedAt           string    `json:"created_at"`
	UpdatedAt           string    `json:"updated_at"`
	CompletedAt         *string   `json:"completed_at,omitempty"`
}

// PlatformStatusEvent represents an event in the platform creation timeline
type PlatformStatusEvent struct {
	ID           string  `json:"id,omitempty"`
	PlatformName string  `json:"platform_name"`
	EventType    string  `json:"event_type"`    // gitops_push, argocd_sync, crossplane_update, cluster_status, error
	Status       string  `json:"status"`        // started, completed, failed
	Message      string  `json:"message"`
	Details      string  `json:"details,omitempty"` // JSON string with additional details
	CreatedAt    string  `json:"created_at"`
}

// PlatformStatusResponse is the API response for platform status
type PlatformStatusResponse struct {
	Status *PlatformStatus        `json:"status"`
	Events []PlatformStatusEvent  `json:"events"`
}

// Status constants
const (
	StatusPending      = "pending"
	StatusInProgress   = "in_progress"
	StatusCompleted    = "completed"
	StatusFailed       = "failed"
	StatusUnknown      = "unknown"
	
	// GitOps specific
	GitOpsStatusPending   = "pending"
	GitOpsStatusPushing   = "pushing"
	GitOpsStatusCompleted = "completed"
	GitOpsStatusFailed    = "failed"
	
	// ArgoCD specific
	ArgoCDStatusPending  = "pending"
	ArgoCDStatusSyncing  = "syncing"
	ArgoCDStatusSynced   = "synced"
	ArgoCDStatusFailed   = "failed"
	ArgoCDStatusUnknown  = "unknown"
	
	// Crossplane specific
	CrossplaneStatusPending      = "pending"
	CrossplaneStatusProvisioning = "provisioning"
	CrossplaneStatusReady        = "ready"
	CrossplaneStatusFailed       = "failed"
	
	// Cluster specific
	ClusterStatusPending  = "pending"
	ClusterStatusCreating = "creating"
	ClusterStatusActive   = "active"
	ClusterStatusFailed   = "failed"
	
	// Event types
	EventTypeGitOpsPush      = "gitops_push"
	EventTypeArgoCDSync      = "argocd_sync"
	EventTypeCrossplaneUpdate = "crossplane_update"
	EventTypeClusterStatus    = "cluster_status"
	EventTypeError            = "error"
)
