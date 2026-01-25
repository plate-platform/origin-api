package database

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/plate-platform/origin-api/internal/config"
	"github.com/plate-platform/origin-api/internal/models"
)

// SupabaseClient handles all Supabase REST API interactions for infrastructure service
type SupabaseClient struct {
	baseURL    string
	anonKey    string
	serviceKey string
	httpClient *http.Client
	enabled    bool
}

// NewSupabaseClient creates a new Supabase client instance
func NewSupabaseClient(cfg config.Supabase) (*SupabaseClient, error) {
	if !cfg.Enabled {
		return &SupabaseClient{enabled: false}, nil
	}

	if cfg.URL == "" {
		return nil, fmt.Errorf("supabase URL is required when enabled")
	}
	if cfg.ServiceKey == "" && cfg.AnonKey == "" {
		return nil, fmt.Errorf("supabase service_key or anon_key is required")
	}

	return &SupabaseClient{
		baseURL:    cfg.URL,
		anonKey:    cfg.AnonKey,
		serviceKey: cfg.ServiceKey,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		enabled: true,
	}, nil
}

// IsEnabled returns whether Supabase is enabled
func (c *SupabaseClient) IsEnabled() bool {
	return c.enabled
}

// getAuthKey returns the appropriate auth key (prefer service key for server operations)
func (c *SupabaseClient) getAuthKey() string {
	if c.serviceKey != "" {
		return c.serviceKey
	}
	return c.anonKey
}

// makeRequest performs an HTTP request to the Supabase REST API
func (c *SupabaseClient) makeRequest(method, endpoint string, body interface{}) (*http.Response, error) {
	if !c.enabled {
		return nil, fmt.Errorf("supabase is not enabled")
	}

	url := fmt.Sprintf("%s/rest/v1/%s", c.baseURL, endpoint)

	var reqBody io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewBuffer(jsonData)
	}

	req, err := http.NewRequest(method, url, reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("apikey", c.getAuthKey())
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.getAuthKey()))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Prefer", "return=representation")

	return c.httpClient.Do(req)
}

// ===== Platform Status Operations =====

// CreatePlatformStatus creates a new platform status record
func (c *SupabaseClient) CreatePlatformStatus(status *models.PlatformStatus) error {
	if !c.enabled {
		return nil // Silently skip if not enabled
	}

	resp, err := c.makeRequest("POST", "platform_status", status)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to create platform status: %s - %s", resp.Status, string(body))
	}

	var created []models.PlatformStatus
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		return fmt.Errorf("failed to decode response: %w", err)
	}

	if len(created) > 0 {
		*status = created[0]
	}

	return nil
}

// GetPlatformStatus retrieves platform status by platform name
func (c *SupabaseClient) GetPlatformStatus(platformName string) (*models.PlatformStatus, error) {
	if !c.enabled {
		return nil, fmt.Errorf("supabase is not enabled")
	}

	endpoint := fmt.Sprintf("platform_status?platform_name=eq.%s&select=*", platformName)
	resp, err := c.makeRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get platform status: %s - %s", resp.Status, string(body))
	}

	var statuses []models.PlatformStatus
	if err := json.NewDecoder(resp.Body).Decode(&statuses); err != nil {
		return nil, fmt.Errorf("failed to decode platform status: %w", err)
	}

	if len(statuses) == 0 {
		return nil, nil
	}

	return &statuses[0], nil
}

// UpdatePlatformStatus updates an existing platform status
func (c *SupabaseClient) UpdatePlatformStatus(platformName string, updates map[string]interface{}) error {
	if !c.enabled {
		return nil
	}

	// Add updated_at timestamp
	updates["updated_at"] = time.Now().UTC().Format(time.RFC3339)

	endpoint := fmt.Sprintf("platform_status?platform_name=eq.%s", platformName)
	resp, err := c.makeRequest("PATCH", endpoint, updates)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to update platform status: %s - %s", resp.Status, string(body))
	}

	return nil
}

// ListPlatformStatuses retrieves all platform statuses
func (c *SupabaseClient) ListPlatformStatuses() ([]models.PlatformStatus, error) {
	if !c.enabled {
		return []models.PlatformStatus{}, nil
	}

	resp, err := c.makeRequest("GET", "platform_status?select=*&order=created_at.desc", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to list platform statuses: %s - %s", resp.Status, string(body))
	}

	var statuses []models.PlatformStatus
	if err := json.NewDecoder(resp.Body).Decode(&statuses); err != nil {
		return nil, fmt.Errorf("failed to decode platform statuses: %w", err)
	}

	return statuses, nil
}

// DeletePlatformStatus deletes a platform status by name
func (c *SupabaseClient) DeletePlatformStatus(platformName string) error {
	if !c.enabled {
		return nil
	}

	endpoint := fmt.Sprintf("platform_status?platform_name=eq.%s", platformName)
	resp, err := c.makeRequest("DELETE", endpoint, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to delete platform status: %s - %s", resp.Status, string(body))
	}

	return nil
}

// ===== Platform Status Events (Audit Log) =====

// AddPlatformStatusEvent adds an event to the platform status history
func (c *SupabaseClient) AddPlatformStatusEvent(event *models.PlatformStatusEvent) error {
	if !c.enabled {
		return nil
	}

	resp, err := c.makeRequest("POST", "platform_status_events", event)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to add platform status event: %s - %s", resp.Status, string(body))
	}

	return nil
}

// GetPlatformStatusEvents retrieves all events for a platform
func (c *SupabaseClient) GetPlatformStatusEvents(platformName string) ([]models.PlatformStatusEvent, error) {
	if !c.enabled {
		return []models.PlatformStatusEvent{}, nil
	}

	endpoint := fmt.Sprintf("platform_status_events?platform_name=eq.%s&select=*&order=created_at.asc", platformName)
	resp, err := c.makeRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get platform status events: %s - %s", resp.Status, string(body))
	}

	var events []models.PlatformStatusEvent
	if err := json.NewDecoder(resp.Body).Decode(&events); err != nil {
		return nil, fmt.Errorf("failed to decode platform status events: %w", err)
	}

	return events, nil
}
