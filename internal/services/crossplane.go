package services

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/plate-platform/origin-api/internal/models"
	"gopkg.in/yaml.v3"
)

// CrossplaneService handles Crossplane manifest generation
type CrossplaneService struct{}

// NewCrossplaneService creates a new CrossplaneService instance
func NewCrossplaneService() *CrossplaneService {
	return &CrossplaneService{}
}

// GeneratePlatformManifests generates all Crossplane manifests for a platform
func (c *CrossplaneService) GeneratePlatformManifests(platform *models.Platform, outputDir string) ([]string, error) {
	// Ensure output directory exists
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create output directory: %w", err)
	}

	var createdFiles []string

	// Generate EKS Cluster manifest
	clusterFile, err := c.generateEKSCluster(platform, outputDir)
	if err != nil {
		return nil, fmt.Errorf("failed to generate EKS cluster manifest: %w", err)
	}
	createdFiles = append(createdFiles, clusterFile)

	// Generate Node Group manifest
	nodeGroupFile, err := c.generateNodeGroup(platform, outputDir)
	if err != nil {
		return nil, fmt.Errorf("failed to generate node group manifest: %w", err)
	}
	createdFiles = append(createdFiles, nodeGroupFile)

	// Generate Kustomization file
	kustomizationFile, err := c.generateKustomization(platform, outputDir, createdFiles)
	if err != nil {
		return nil, fmt.Errorf("failed to generate kustomization: %w", err)
	}
	createdFiles = append(createdFiles, kustomizationFile)

	return createdFiles, nil
}

// generateEKSCluster generates the EKS cluster Crossplane manifest
func (c *CrossplaneService) generateEKSCluster(platform *models.Platform, outputDir string) (string, error) {
	// Extract subnet IDs
	subnetIDs := make([]string, len(platform.Subnets))
	for i, subnet := range platform.Subnets {
		subnetIDs[i] = subnet.ID
	}

	// Build labels from tags
	labels := map[string]string{
		"app.kubernetes.io/managed-by": "plate-origin",
		"platform":                      platform.Name,
	}
	for _, tag := range platform.Tags {
		if tag.Key != "" {
			labels[sanitizeLabelKey(tag.Key)] = tag.Value
		}
	}

	manifest := map[string]interface{}{
		"apiVersion": "eks.aws.crossplane.io/v1beta1",
		"kind":       "Cluster",
		"metadata": map[string]interface{}{
			"name":   platform.ClusterName,
			"labels": labels,
		},
		"spec": map[string]interface{}{
			"forProvider": map[string]interface{}{
				"region":  platform.Region,
				"version": platform.K8sVersion,
				"resourcesVpcConfig": map[string]interface{}{
					"subnetIds": subnetIDs,
					"vpcId":     platform.VpcID,
					"endpointPrivateAccess": true,
					"endpointPublicAccess":  true,
				},
				"tags": tagsToMap(platform.Tags),
			},
			"writeConnectionSecretToRef": map[string]interface{}{
				"name":      fmt.Sprintf("%s-connection", platform.ClusterName),
				"namespace": "crossplane-system",
			},
		},
	}

	filename := filepath.Join(outputDir, "cluster.yaml")
	if err := writeYAMLFile(filename, manifest); err != nil {
		return "", err
	}

	return filename, nil
}

// generateNodeGroup generates the EKS node group Crossplane manifest
func (c *CrossplaneService) generateNodeGroup(platform *models.Platform, outputDir string) (string, error) {
	// Get private subnet IDs for node group
	var privateSubnetIDs []string
	for _, subnet := range platform.Subnets {
		if subnet.Type == "private" {
			privateSubnetIDs = append(privateSubnetIDs, subnet.ID)
		}
	}
	// If no private subnets, use all subnets
	if len(privateSubnetIDs) == 0 {
		for _, subnet := range platform.Subnets {
			privateSubnetIDs = append(privateSubnetIDs, subnet.ID)
		}
	}

	// Calculate desired size
	desiredSize := platform.MinNodes
	if desiredSize < 1 {
		desiredSize = 2
	}

	nodeGroupName := fmt.Sprintf("%s-nodegroup", platform.ClusterName)

	manifest := map[string]interface{}{
		"apiVersion": "eks.aws.crossplane.io/v1alpha1",
		"kind":       "NodeGroup",
		"metadata": map[string]interface{}{
			"name": nodeGroupName,
			"labels": map[string]string{
				"app.kubernetes.io/managed-by": "plate-origin",
				"platform":                      platform.Name,
				"cluster":                       platform.ClusterName,
			},
		},
		"spec": map[string]interface{}{
			"forProvider": map[string]interface{}{
				"region":      platform.Region,
				"clusterName": platform.ClusterName,
				"subnetIds":   privateSubnetIDs,
				"scalingConfig": map[string]interface{}{
					"desiredSize": desiredSize,
					"maxSize":     platform.MaxNodes,
					"minSize":     platform.MinNodes,
				},
				"instanceTypes": []string{platform.InstanceType},
				"capacityType":  "ON_DEMAND",
				"tags":          tagsToMap(platform.Tags),
			},
		},
	}

	filename := filepath.Join(outputDir, "nodegroup.yaml")
	if err := writeYAMLFile(filename, manifest); err != nil {
		return "", err
	}

	return filename, nil
}

// generateKustomization generates a kustomization.yaml for the platform
func (c *CrossplaneService) generateKustomization(platform *models.Platform, outputDir string, files []string) (string, error) {
	// Extract just the filenames
	var resources []string
	for _, f := range files {
		resources = append(resources, filepath.Base(f))
	}

	manifest := map[string]interface{}{
		"apiVersion": "kustomize.config.k8s.io/v1beta1",
		"kind":       "Kustomization",
		"resources":  resources,
		"commonLabels": map[string]string{
			"platform":                      platform.Name,
			"app.kubernetes.io/managed-by": "plate-origin",
		},
	}

	filename := filepath.Join(outputDir, "kustomization.yaml")
	if err := writeYAMLFile(filename, manifest); err != nil {
		return "", err
	}

	return filename, nil
}

// writeYAMLFile writes a map to a YAML file
func writeYAMLFile(filename string, data interface{}) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create file %s: %w", filename, err)
	}
	defer file.Close()

	encoder := yaml.NewEncoder(file)
	encoder.SetIndent(2)
	if err := encoder.Encode(data); err != nil {
		return fmt.Errorf("failed to encode YAML: %w", err)
	}

	return nil
}

// tagsToMap converts Tag slice to map
func tagsToMap(tags []models.Tag) map[string]string {
	result := make(map[string]string)
	for _, tag := range tags {
		if tag.Key != "" {
			result[tag.Key] = tag.Value
		}
	}
	return result
}

// sanitizeLabelKey sanitizes a string to be a valid Kubernetes label key
func sanitizeLabelKey(key string) string {
	// Replace spaces and special characters
	key = strings.ToLower(key)
	key = strings.ReplaceAll(key, " ", "-")
	key = strings.ReplaceAll(key, "_", "-")
	return key
}
