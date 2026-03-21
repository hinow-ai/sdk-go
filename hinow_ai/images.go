package hinow_ai

import (
	"context"
	"encoding/json"
	"net/http"
)

// ImagesService handles image generation
type ImagesService struct {
	client *Client
}

// ImageRequest represents an image generation request
type ImageRequest struct {
	Model             string   `json:"model"`
	Prompt            string   `json:"prompt"`
	N                 int      `json:"n,omitempty"`
	Width             int      `json:"width,omitempty"`
	Height            int      `json:"height,omitempty"`
	AspectRatio       string   `json:"aspect_ratio,omitempty"`
	OutputFormat      string   `json:"output_format,omitempty"`
	Quality           string   `json:"quality,omitempty"`
	Style             string   `json:"style,omitempty"`
	NumInferenceSteps int      `json:"num_inference_steps,omitempty"`
	GuidanceScale     float64  `json:"guidance_scale,omitempty"`
	Seed              *int64   `json:"seed,omitempty"`
}

// ImageEditRequest represents an image edit request
type ImageEditRequest struct {
	Model        string   `json:"model"`
	Prompt       string   `json:"prompt"`
	Image        string   `json:"image,omitempty"`
	Images       []string `json:"images,omitempty"`
	Mask         string   `json:"mask,omitempty"`
	AspectRatio  string   `json:"aspect_ratio,omitempty"`
	OutputFormat string   `json:"output_format,omitempty"`
}

// ImageData represents a generated image
type ImageData struct {
	URL           string `json:"url,omitempty"`
	B64JSON       string `json:"b64_json,omitempty"`
	RevisedPrompt string `json:"revised_prompt,omitempty"`
}

// ImageResponse represents an image generation response
type ImageResponse struct {
	Created  int64       `json:"created"`
	Data     []ImageData `json:"data"`
	Model    string      `json:"model,omitempty"`
	Provider string      `json:"provider,omitempty"`
}

// Generate generates images from a text prompt
func (s *ImagesService) Generate(ctx context.Context, req *ImageRequest) (*ImageResponse, error) {
	body := map[string]interface{}{
		"model":  req.Model,
		"prompt": req.Prompt,
	}

	params := make(map[string]interface{})

	if req.N > 1 {
		params["n"] = req.N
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
	if req.Quality != "" {
		params["quality"] = req.Quality
	}
	if req.Style != "" {
		params["style"] = req.Style
	}
	if req.NumInferenceSteps > 0 {
		params["num_inference_steps"] = req.NumInferenceSteps
	}
	if req.GuidanceScale > 0 {
		params["guidance_scale"] = req.GuidanceScale
	}
	if req.Seed != nil {
		params["seed"] = *req.Seed
	}

	if len(params) > 0 {
		body["parameters"] = params
	}

	var rawResp struct {
		Success bool  `json:"success"`
		Created int64 `json:"created"`
		Data    struct {
			URLs     []string `json:"urls"`
			Model    string   `json:"model"`
			Provider string   `json:"provider"`
		} `json:"data"`
	}

	jsonBody, _ := json.Marshal(body)
	if err := s.client.request(ctx, http.MethodPost, "/v1/images", json.RawMessage(jsonBody), &rawResp); err != nil {
		return nil, err
	}

	resp := &ImageResponse{
		Created:  rawResp.Created,
		Model:    rawResp.Data.Model,
		Provider: rawResp.Data.Provider,
		Data:     make([]ImageData, len(rawResp.Data.URLs)),
	}

	for i, url := range rawResp.Data.URLs {
		resp.Data[i] = ImageData{URL: url}
	}

	return resp, nil
}

// Edit edits an existing image (image-to-image)
func (s *ImagesService) Edit(ctx context.Context, req *ImageEditRequest) (*ImageResponse, error) {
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

	if req.Mask != "" {
		body["mask"] = req.Mask
	}

	params := make(map[string]interface{})

	if req.AspectRatio != "" {
		params["aspect_ratio"] = req.AspectRatio
	}
	if req.OutputFormat != "" {
		params["output_format"] = req.OutputFormat
	}

	if len(params) > 0 {
		body["parameters"] = params
	}

	var rawResp struct {
		Success bool  `json:"success"`
		Created int64 `json:"created"`
		Data    struct {
			URLs     []string `json:"urls"`
			Model    string   `json:"model"`
			Provider string   `json:"provider"`
		} `json:"data"`
	}

	jsonBody, _ := json.Marshal(body)
	if err := s.client.request(ctx, http.MethodPost, "/v1/images", json.RawMessage(jsonBody), &rawResp); err != nil {
		return nil, err
	}

	resp := &ImageResponse{
		Created:  rawResp.Created,
		Model:    rawResp.Data.Model,
		Provider: rawResp.Data.Provider,
		Data:     make([]ImageData, len(rawResp.Data.URLs)),
	}

	for i, url := range rawResp.Data.URLs {
		resp.Data[i] = ImageData{URL: url}
	}

	return resp, nil
}
