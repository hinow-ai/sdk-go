package hinow_ai

import (
	"context"
	"encoding/json"
	"net/http"
)

// AudioService handles audio operations
type AudioService struct {
	client *Client
}

// SpeechRequest represents a text-to-speech request
type SpeechRequest struct {
	Model        string  `json:"model"`
	Input        string  `json:"input"`
	Voice        string  `json:"voice,omitempty"`
	VoiceID      string  `json:"voice_id,omitempty"`
	VoiceGender  string  `json:"voice_gender,omitempty"`
	Language     string  `json:"language,omitempty"`
	Speed        float64 `json:"speed,omitempty"`
	OutputFormat string  `json:"output_format,omitempty"`
}

// SpeechResponse represents a text-to-speech response
type SpeechResponse struct {
	AudioURL  string  `json:"audio_url,omitempty"`
	AudioData []byte  `json:"audio_data,omitempty"`
	Duration  float64 `json:"duration,omitempty"`
	Provider  string  `json:"provider,omitempty"`
}

// TranscriptionRequest represents a speech-to-text request
type TranscriptionRequest struct {
	Model    string `json:"model"`
	AudioURL string `json:"audio_url,omitempty"`
	Audio    string `json:"audio,omitempty"` // base64 encoded
	Language string `json:"language,omitempty"`
}

// TranscriptionSegment represents a segment of transcribed audio
type TranscriptionSegment struct {
	ID    int     `json:"id"`
	Start float64 `json:"start"`
	End   float64 `json:"end"`
	Text  string  `json:"text"`
}

// TranscriptionResponse represents a speech-to-text response
type TranscriptionResponse struct {
	Text     string                 `json:"text"`
	Language string                 `json:"language,omitempty"`
	Duration float64                `json:"duration,omitempty"`
	Segments []TranscriptionSegment `json:"segments,omitempty"`
}

// CreateSpeech generates speech from text
func (s *AudioService) CreateSpeech(ctx context.Context, req *SpeechRequest) (*SpeechResponse, error) {
	body := map[string]interface{}{
		"model":  req.Model,
		"prompt": req.Input, // API uses "prompt" not "input"
	}

	params := make(map[string]interface{})

	if req.Voice != "" {
		params["voice_id"] = req.Voice
	}
	if req.VoiceID != "" {
		params["voice_id"] = req.VoiceID
	}
	if req.VoiceGender != "" {
		params["voice_gender"] = req.VoiceGender
	}
	if req.Language != "" {
		params["language"] = req.Language
	}
	if req.Speed > 0 {
		params["speed"] = req.Speed
	}
	if req.OutputFormat != "" {
		params["output_format"] = req.OutputFormat
	}

	if len(params) > 0 {
		body["parameters"] = params
	}

	var rawResp struct {
		Success bool `json:"success"`
		Data    struct {
			URLs     []string `json:"urls"`
			Duration float64  `json:"duration"`
			Provider string   `json:"provider"`
		} `json:"data"`
	}

	jsonBody, _ := json.Marshal(body)
	if err := s.client.request(ctx, http.MethodPost, "/v1/audio/speech", json.RawMessage(jsonBody), &rawResp); err != nil {
		return nil, err
	}

	resp := &SpeechResponse{
		Duration: rawResp.Data.Duration,
		Provider: rawResp.Data.Provider,
	}

	if len(rawResp.Data.URLs) > 0 {
		resp.AudioURL = rawResp.Data.URLs[0]
	}

	return resp, nil
}

// CreateTranscription transcribes audio to text
func (s *AudioService) CreateTranscription(ctx context.Context, req *TranscriptionRequest) (*TranscriptionResponse, error) {
	body := map[string]interface{}{
		"model": req.Model,
	}

	if req.AudioURL != "" {
		body["audio_url"] = req.AudioURL
	} else if req.Audio != "" {
		body["audio"] = req.Audio
	}

	params := make(map[string]interface{})

	if req.Language != "" {
		params["language"] = req.Language
	}

	if len(params) > 0 {
		body["parameters"] = params
	}

	var rawResp struct {
		Success bool `json:"success"`
		Data    struct {
			Text     string                 `json:"text"`
			Language string                 `json:"language"`
			Duration float64                `json:"duration"`
			Segments []TranscriptionSegment `json:"segments"`
		} `json:"data"`
	}

	jsonBody, _ := json.Marshal(body)
	if err := s.client.request(ctx, http.MethodPost, "/v1/audio/transcriptions", json.RawMessage(jsonBody), &rawResp); err != nil {
		return nil, err
	}

	return &TranscriptionResponse{
		Text:     rawResp.Data.Text,
		Language: rawResp.Data.Language,
		Duration: rawResp.Data.Duration,
		Segments: rawResp.Data.Segments,
	}, nil
}
