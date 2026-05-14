package api

import "context"

type FeaturesResponse struct {
	Body struct {
		Service   string          `json:"service"`
		Tier      string          `json:"tier"`
		Version   string          `json:"version"`
		Features  map[string]bool `json:"features"`
		Providers []string        `json:"providers"`
	}
}

func (s *Server) HumaGetFeatures(ctx context.Context, input *struct{}) (*FeaturesResponse, error) {
	resp := &FeaturesResponse{}
	resp.Body.Service = "origin"
	resp.Body.Tier = "oss"
	resp.Body.Version = "1.0.0"
	resp.Body.Features = map[string]bool{
		"namespaces":     true,
		"environments":   true,
		"infrastructure": true,
	}
	resp.Body.Providers = []string{"kubernetes"}
	return resp, nil
}
