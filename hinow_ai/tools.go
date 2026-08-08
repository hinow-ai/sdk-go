package hinow_ai

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// ToolsService covers web search and website contact extraction.
//
// Two execution models live here, and the difference matters:
//
//   - Search answers on the spot. One call, one result.
//   - WebsiteContacts starts a crawl and hands back a job. The result arrives
//     later, so either poll Jobs.Retrieve yourself or call
//     WebsiteContactsAndWait and let the SDK do the waiting.
type ToolsService struct {
	client *Client

	// Jobs reports where an asynchronous tool run stands.
	Jobs *ToolJobsService
}

func newToolsService(c *Client) *ToolsService {
	return &ToolsService{client: c, Jobs: &ToolJobsService{client: c}}
}

// The nine kinds of web search.
const (
	SearchTypeSearch       = "search"
	SearchTypeImages       = "images"
	SearchTypeNews         = "news"
	SearchTypeVideos       = "videos"
	SearchTypePlaces       = "places"
	SearchTypeShopping     = "shopping"
	SearchTypeScholar      = "scholar"
	SearchTypePatents      = "patents"
	SearchTypeAutocomplete = "autocomplete"
)

var searchTypes = []string{
	SearchTypeSearch, SearchTypeImages, SearchTypeNews, SearchTypeVideos,
	SearchTypePlaces, SearchTypeShopping, SearchTypeScholar, SearchTypePatents,
	SearchTypeAutocomplete,
}

var finishedStates = map[string]bool{"succeeded": true, "failed": true, "cancelled": true}

// SearchRequest asks the web a question.
type SearchRequest struct {
	Query string `json:"query"`
	// Type defaults to "search". See the SearchType constants.
	Type string `json:"type,omitempty"`
	// Country biases the results, e.g. "br".
	Country string `json:"country,omitempty"`
	// Lang is the language of the results, e.g. "pt-br".
	Lang string `json:"lang,omitempty"`
}

// SearchResponse is what a search answered.
type SearchResponse struct {
	Query string `json:"query"`
	Type  string `json:"type"`
	// Results is empty for "autocomplete", which fills Suggestions instead.
	Results []SearchResult `json:"results"`
	// Suggestions is filled only by "autocomplete".
	Suggestions  []string `json:"suggestions"`
	TotalResults int      `json:"total_results"`
	// Cost is in US dollars.
	Cost           float64 `json:"cost"`
	ResponseTimeMs int     `json:"response_time_ms"`
}

// SearchResult is one hit. Which fields are filled depends on the search type:
// "places" fills Address and Phone, "news" fills Source and Date, and so on.
type SearchResult struct {
	Position     int     `json:"position,omitempty"`
	Title        string  `json:"title,omitempty"`
	URL          string  `json:"url,omitempty"`
	Link         string  `json:"link,omitempty"`
	Snippet      string  `json:"snippet,omitempty"`
	Source       string  `json:"source,omitempty"`
	Date         string  `json:"date,omitempty"`
	ImageURL     string  `json:"image_url,omitempty"`
	ThumbnailURL string  `json:"thumbnail_url,omitempty"`
	Channel      string  `json:"channel,omitempty"`
	Duration     string  `json:"duration,omitempty"`
	Address      string  `json:"address,omitempty"`
	Category     string  `json:"category,omitempty"`
	Phone        string  `json:"phone,omitempty"`
	Website      string  `json:"website,omitempty"`
	Rating       float64 `json:"rating,omitempty"`
	Price        string  `json:"price,omitempty"`
	Delivery     string  `json:"delivery,omitempty"`
	Latitude     float64 `json:"latitude,omitempty"`
	Longitude    float64 `json:"longitude,omitempty"`
	Width        int     `json:"width,omitempty"`
	Height       int     `json:"height,omitempty"`
}

// Search queries the web. It answers immediately — there is no job to follow.
func (s *ToolsService) Search(ctx context.Context, req *SearchRequest) (*SearchResponse, error) {
	if req == nil || req.Query == "" {
		return nil, fmt.Errorf("hinow: a search needs a Query")
	}

	if req.Type == "" {
		req.Type = SearchTypeSearch
	}

	valid := false
	for _, candidate := range searchTypes {
		if req.Type == candidate {
			valid = true
			break
		}
	}
	if !valid {
		return nil, fmt.Errorf("hinow: unknown search type %q; valid: %v", req.Type, searchTypes)
	}

	// Tool payloads arrive wrapped in {"data": ..., "success": true}.
	var envelope struct {
		Data *SearchResponse `json:"data"`
	}

	if err := s.client.request(ctx, http.MethodPost, "/v1/tools/search", req, &envelope); err != nil {
		return nil, err
	}
	if envelope.Data == nil {
		return nil, fmt.Errorf("hinow: the search response carried no data")
	}

	return envelope.Data, nil
}

// WebsiteContactsRequest describes a crawl.
type WebsiteContactsRequest struct {
	Websites []string `json:"websites"`
	// MaxDepth is how many links deep to follow.
	MaxDepth int `json:"maxDepth,omitempty"`
	// MaxLinksPerPage caps how wide each page goes.
	MaxLinksPerPage int      `json:"maxLinksPerPage,omitempty"`
	ScrapeTypes     []string `json:"scrapeTypes,omitempty"`
}

// ToolJob is an asynchronous tool run.
type ToolJob struct {
	// JobID: note the name. The API returns "job_id", not "id".
	JobID string `json:"job_id"`
	Tool  string `json:"tool"`
	// Status is queued, running, succeeded, failed or cancelled.
	Status  string `json:"status"`
	PollURL string `json:"poll_url,omitempty"`
	// Cost is what the job actually cost, once it finished.
	Cost float64 `json:"cost,omitempty"`
	// EstimatedMaxCost is what it might cost, quoted when the job is accepted.
	EstimatedMaxCost float64 `json:"estimated_max_cost,omitempty"`
	// Cached is true when the answer came from cache, and nothing was charged.
	Cached bool   `json:"cached,omitempty"`
	Error  string `json:"error,omitempty"`
	// Result is filled once Status is "succeeded".
	Result *ContactsResult `json:"result,omitempty"`
}

// ContactsResult is what a crawl found.
type ContactsResult struct {
	Items []ContactItem `json:"items"`
	Units int           `json:"units"`
}

// ContactItem is one finding.
type ContactItem struct {
	// Type is email, phone or social.
	Type string `json:"type"`
	// Value is the address, number or handle.
	Value string `json:"value"`
	// SourceURL is the page where it appeared. The tag spells it out because
	// this one field arrives as camelCase while the rest of the API is
	// snake_case.
	SourceURL string `json:"sourceUrl"`
	// Platform is set for social profiles: GitHub, LinkedIn, and so on.
	Platform string `json:"platform,omitempty"`
	// URL is the full profile link, for social profiles.
	URL string `json:"url,omitempty"`
}

// WebsiteContacts starts a crawl for e-mails, phone numbers and social
// profiles, and returns as soon as it is accepted.
func (s *ToolsService) WebsiteContacts(ctx context.Context, req *WebsiteContactsRequest) (*ToolJob, error) {
	if req == nil || len(req.Websites) == 0 {
		return nil, fmt.Errorf("hinow: a crawl needs at least one website")
	}

	var envelope struct {
		Data *ToolJob `json:"data"`
	}

	if err := s.client.request(ctx, http.MethodPost, "/v1/tools/website-contacts", req, &envelope); err != nil {
		return nil, err
	}
	if envelope.Data == nil {
		return nil, fmt.Errorf("hinow: the crawl was accepted but no job came back")
	}

	return envelope.Data, nil
}

// WaitOptions tunes how long to keep polling.
type WaitOptions struct {
	Timeout      time.Duration
	PollInterval time.Duration
	// OnPoll, when set, is called with every intermediate state.
	OnPoll func(*ToolJob)
}

// WebsiteContactsAndWait crawls and waits for the contacts. It fails when the
// job fails, so a returned job always carries a Result.
func (s *ToolsService) WebsiteContactsAndWait(
	ctx context.Context,
	req *WebsiteContactsRequest,
	opts *WaitOptions,
) (*ToolJob, error) {
	job, err := s.WebsiteContacts(ctx, req)
	if err != nil {
		return nil, err
	}

	return s.WaitForJob(ctx, job, opts)
}

// WaitForJob polls until the job stops moving. Shared by every async tool.
func (s *ToolsService) WaitForJob(ctx context.Context, job *ToolJob, opts *WaitOptions) (*ToolJob, error) {
	timeout := 5 * time.Minute
	interval := 3 * time.Second
	var onPoll func(*ToolJob)

	if opts != nil {
		if opts.Timeout > 0 {
			timeout = opts.Timeout
		}
		if opts.PollInterval > 0 {
			interval = opts.PollInterval
		}
		onPoll = opts.OnPoll
	}

	deadline := time.Now().Add(timeout)
	current := job

	for !finishedStates[current.Status] {
		if time.Now().After(deadline) {
			return nil, fmt.Errorf(
				"hinow: tool job %s did not finish within %s (status: %s)",
				current.JobID, timeout, current.Status)
		}

		select {
		case <-time.After(interval):
		case <-ctx.Done():
			return nil, ctx.Err()
		}

		updated, err := s.Jobs.Retrieve(ctx, current.JobID)
		if err != nil {
			return nil, err
		}
		current = updated

		if onPoll != nil {
			onPoll(current)
		}
	}

	if current.Status != "succeeded" {
		if current.Error != "" {
			return nil, fmt.Errorf("hinow: tool job %s %s: %s", current.JobID, current.Status, current.Error)
		}
		return nil, fmt.Errorf("hinow: tool job %s %s", current.JobID, current.Status)
	}

	return current, nil
}

// ToolJobsService reads the state of an asynchronous tool run.
type ToolJobsService struct {
	client *Client
}

// Retrieve says where a job stands. It carries Result once it succeeds.
func (s *ToolJobsService) Retrieve(ctx context.Context, jobID string) (*ToolJob, error) {
	var envelope struct {
		Data *ToolJob `json:"data"`
	}

	path := "/v1/tools/jobs/" + encodePath(jobID)
	if err := s.client.request(ctx, http.MethodGet, path, nil, &envelope); err != nil {
		return nil, err
	}
	if envelope.Data == nil {
		return nil, fmt.Errorf("hinow: job %s not found", jobID)
	}

	return envelope.Data, nil
}
