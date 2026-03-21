package hinow_ai

import (
	"context"
	"encoding/json"
	"net/http"
)

// VideoService handles video generation
type VideoService struct {
	client *Client
}

// VideoRequest represents a video generation request
type VideoRequest struct {
	Model        string   `json:"model"`
	Prompt       string   `json:"prompt"`
	Image        string   `json:"image,omitempty"`
	Images       []string `json:"images,omitempty"`
	Duration     float64  `json:"duration,omitempty"`
	FPS          int      `json:"fps,omitempty"`
	Width        int      `json:"width,omitempty"`
	Height       int      `json:"height,omitempty"`
	AspectRatio  string   `json:"aspect_ratio,omitempty"`
	OutputFormat string   `json:"output_format,omitempty"`
	Seed         *int64   `json:"seed,omitempty"`
}

// VideoData represents a generated video
type VideoData struct {
	URL          string  `json:"url"`
	ThumbnailURL string  `json:"thumbnail_url,omitempty"`
	Duration     float64 `json:"duration,omitempty"`
}

// VideoResponse represents a video generation response
type VideoResponse struct {
	Data     []VideoData `json:"data"`
	Model    string      `json:"model,omitempty"`
	Provider string      `json:"provider,omitempty"`
}

// Generate generates a video from text or image
func (s *VideoService) Generate(ctx context.Context, req *VideoRequest) (*VideoResponse, error) {
	body := map[string]interface{}{
		"model":  req.Model,
		"prompt": req.Prompt,
	}

	// Support both single image and array
	if len(req.Images) > 0 {
		body["images"] = req.Images
	} else if req.Image != "" {
		body["images"] = []string{req.Image}
	}

	params := make(map[string]interface{})

	if req.Duration > 0 {
		params["duration"] = req.Duration
	}
	if req.FPS > 0 {
		params["fps"] = req.FPS
	}
	if req.Width > 0 {
		params["width"] = req.Width
	}
	if req.Height > 0 {
		params["height"] = req.Height
	}
	if req.AspectRatio != "" {
		params["aspect_ratio"] = req.AspectRatio
	}
	if req.OutputFormat != "" {
		params["output_format"] = req.OutputFormat
	}
	if req.Seed != nil {
		params["seed"] = *req.Seed
	}

	if len(params) > 0 {
		body["parameters"] = params
	}

	var rawResp struct {
		Success bool `json:"success"`
		Data    struct {
			URLs     []string `json:"urls"`
			Model    string   `json:"model"`
			Provider string   `json:"provider"`
		} `json:"data"`
	}

	jsonBody, _ := json.Marshal(body)
	if err := s.client.request(ctx, http.MethodPost, "/v1/videos", json.RawMessage(jsonBody), &rawResp); err != nil {
		return nil, err
	}

	resp := &VideoResponse{
		Model:    rawResp.Data.Model,
		Provider: rawResp.Data.Provider,
		Data:     make([]VideoData, len(rawResp.Data.URLs)),
	}

	for i, url := range rawResp.Data.URLs {
		resp.Data[i] = VideoData{URL: url}
	}

	return resp, nil
}
