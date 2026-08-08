package hinow_ai

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// FilesService uploads documents so assistants and vector stores can read them.
type FilesService struct {
	client *Client
}

// FileObject is an uploaded document.
type FileObject struct {
	ID        string `json:"id"`
	Object    string `json:"object"`
	Bytes     int64  `json:"bytes"`
	CreatedAt int64  `json:"created_at"`
	Filename  string `json:"filename"`
	Purpose   string `json:"purpose"`
}

// FileList is a page of uploads.
type FileList struct {
	Object string       `json:"object"`
	Data   []FileObject `json:"data"`
}

// DeletionStatus is what a delete answers.
type DeletionStatus struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Deleted bool   `json:"deleted"`
}

// CreateFromPath uploads a file from disk. Purpose is usually "assistants".
func (s *FilesService) CreateFromPath(ctx context.Context, path, purpose string) (*FileObject, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("hinow: cannot read %s: %w", path, err)
	}

	return s.Upload(ctx, content, filepath.Base(path), purpose)
}

// Upload sends content you already have in memory.
func (s *FilesService) Upload(ctx context.Context, content []byte, fileName, purpose string) (*FileObject, error) {
	if purpose == "" {
		purpose = "assistants"
	}

	var result FileObject
	err := s.client.requestMultipart(
		ctx, "/v1/files",
		map[string]string{"purpose": purpose},
		"file", fileName, content,
		&result,
	)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// List returns the uploads on the account.
func (s *FilesService) List(ctx context.Context, purpose string, limit int) (*FileList, error) {
	values := map[string]string{"purpose": purpose}
	if limit > 0 {
		values["limit"] = strconv.Itoa(limit)
	}

	var result FileList
	if err := s.client.request(ctx, http.MethodGet, "/v1/files"+query(values), nil, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// Retrieve reads one upload.
func (s *FilesService) Retrieve(ctx context.Context, fileID string) (*FileObject, error) {
	var result FileObject
	path := "/v1/files/" + encodePath(fileID)
	if err := s.client.request(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// Content downloads the raw bytes of a file you uploaded.
func (s *FilesService) Content(ctx context.Context, fileID string) ([]byte, error) {
	return s.client.requestRaw(ctx, "/v1/files/"+encodePath(fileID)+"/content")
}

// Delete removes an upload.
func (s *FilesService) Delete(ctx context.Context, fileID string) (*DeletionStatus, error) {
	var result DeletionStatus
	path := "/v1/files/" + encodePath(fileID)
	if err := s.client.request(ctx, http.MethodDelete, path, nil, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// VectorStoresService holds searchable knowledge, in the OpenAI shape.
//
// The same storage is exposed twice by the API: here, so code written against
// OpenAI ports over unchanged, and under client.Rag, which adds the search
// endpoint that has no OpenAI equivalent.
type VectorStoresService struct {
	client *Client

	Files       *VectorStoreFilesService
	FileBatches *VectorStoreFileBatchesService
}

func newVectorStoresService(c *Client) *VectorStoresService {
	return &VectorStoresService{
		client:      c,
		Files:       &VectorStoreFilesService{client: c},
		FileBatches: &VectorStoreFileBatchesService{client: c},
	}
}

// VectorStore is one knowledge base.
type VectorStore struct {
	ID         string            `json:"id"`
	Object     string            `json:"object"`
	CreatedAt  int64             `json:"created_at"`
	Name       string            `json:"name,omitempty"`
	UsageBytes int64             `json:"usage_bytes,omitempty"`
	Status     string            `json:"status,omitempty"`
	FileCounts *FileCounts       `json:"file_counts,omitempty"`
	Metadata   map[string]string `json:"metadata,omitempty"`
}

// FileCounts tallies the files in a store.
type FileCounts struct {
	InProgress int `json:"in_progress"`
	Completed  int `json:"completed"`
	Failed     int `json:"failed"`
	Cancelled  int `json:"cancelled"`
	Total      int `json:"total"`
}

// VectorStoreList is a page of stores.
type VectorStoreList struct {
	Object string        `json:"object"`
	Data   []VectorStore `json:"data"`
}

// VectorStoreFile is a file attached to a store.
type VectorStoreFile struct {
	ID            string `json:"id"`
	Object        string `json:"object"`
	CreatedAt     int64  `json:"created_at"`
	VectorStoreID string `json:"vector_store_id"`
	// Status is in_progress, completed, cancelled or failed.
	Status     string          `json:"status"`
	UsageBytes int64           `json:"usage_bytes,omitempty"`
	LastError  json.RawMessage `json:"last_error,omitempty"`
}

// VectorStoreFileList is a page of attached files.
type VectorStoreFileList struct {
	Object string            `json:"object"`
	Data   []VectorStoreFile `json:"data"`
}

// VectorStoreFileBatch attaches several files at once.
type VectorStoreFileBatch struct {
	ID            string      `json:"id"`
	Object        string      `json:"object"`
	CreatedAt     int64       `json:"created_at"`
	VectorStoreID string      `json:"vector_store_id"`
	Status        string      `json:"status"`
	FileCounts    *FileCounts `json:"file_counts,omitempty"`
}

// VectorStoreRequest creates or updates a store.
type VectorStoreRequest struct {
	Name     string            `json:"name,omitempty"`
	FileIDs  []string          `json:"file_ids,omitempty"`
	Metadata map[string]string `json:"metadata,omitempty"`
}

// Create makes a new store.
func (s *VectorStoresService) Create(ctx context.Context, req *VectorStoreRequest) (*VectorStore, error) {
	if req == nil {
		req = &VectorStoreRequest{}
	}

	var result VectorStore
	if err := s.client.request(ctx, http.MethodPost, "/v1/vector_stores", req, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// List returns the stores on the account.
func (s *VectorStoresService) List(ctx context.Context, limit int) (*VectorStoreList, error) {
	values := map[string]string{}
	if limit > 0 {
		values["limit"] = strconv.Itoa(limit)
	}

	var result VectorStoreList
	if err := s.client.request(ctx, http.MethodGet, "/v1/vector_stores"+query(values), nil, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// Retrieve reads one store.
func (s *VectorStoresService) Retrieve(ctx context.Context, id string) (*VectorStore, error) {
	var result VectorStore
	path := "/v1/vector_stores/" + encodePath(id)
	if err := s.client.request(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// Update changes a store.
func (s *VectorStoresService) Update(ctx context.Context, id string, req *VectorStoreRequest) (*VectorStore, error) {
	var result VectorStore
	path := "/v1/vector_stores/" + encodePath(id)
	if err := s.client.request(ctx, http.MethodPost, path, req, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// Delete removes a store.
func (s *VectorStoresService) Delete(ctx context.Context, id string) (*DeletionStatus, error) {
	var result DeletionStatus
	path := "/v1/vector_stores/" + encodePath(id)
	if err := s.client.request(ctx, http.MethodDelete, path, nil, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// VectorStoreFilesService manages the files inside one store.
type VectorStoreFilesService struct {
	client *Client
}

// Create attaches a file you already uploaded. Indexing then runs on the
// server, so the status starts at "in_progress".
func (s *VectorStoreFilesService) Create(ctx context.Context, vectorStoreID, fileID string) (*VectorStoreFile, error) {
	body := map[string]string{"file_id": fileID}

	var result VectorStoreFile
	path := "/v1/vector_stores/" + encodePath(vectorStoreID) + "/files"
	if err := s.client.request(ctx, http.MethodPost, path, body, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// List returns the files attached to a store.
func (s *VectorStoreFilesService) List(ctx context.Context, vectorStoreID string, limit int) (*VectorStoreFileList, error) {
	values := map[string]string{}
	if limit > 0 {
		values["limit"] = strconv.Itoa(limit)
	}

	var result VectorStoreFileList
	path := "/v1/vector_stores/" + encodePath(vectorStoreID) + "/files" + query(values)
	if err := s.client.request(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// Retrieve reads one attached file, including its indexing status.
func (s *VectorStoreFilesService) Retrieve(ctx context.Context, vectorStoreID, fileID string) (*VectorStoreFile, error) {
	var result VectorStoreFile
	path := "/v1/vector_stores/" + encodePath(vectorStoreID) + "/files/" + encodePath(fileID)
	if err := s.client.request(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// Poll waits until the server finishes indexing. Searching before it does
// returns nothing, with no error, so this is worth calling.
func (s *VectorStoreFilesService) Poll(ctx context.Context, vectorStoreID, fileID string) (*VectorStoreFile, error) {
	deadline := time.Now().Add(5 * time.Minute)

	for time.Now().Before(deadline) {
		file, err := s.Retrieve(ctx, vectorStoreID, fileID)
		if err != nil {
			return nil, err
		}
		if file.Status != "in_progress" {
			return file, nil
		}

		select {
		case <-time.After(2 * time.Second):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}

	return nil, fmt.Errorf("hinow: file %s was still indexing after 5m", fileID)
}

// Delete detaches a file from a store.
func (s *VectorStoreFilesService) Delete(ctx context.Context, vectorStoreID, fileID string) (*DeletionStatus, error) {
	var result DeletionStatus
	path := "/v1/vector_stores/" + encodePath(vectorStoreID) + "/files/" + encodePath(fileID)
	if err := s.client.request(ctx, http.MethodDelete, path, nil, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// VectorStoreFileBatchesService attaches several files in one call.
type VectorStoreFileBatchesService struct {
	client *Client
}

// Create attaches a batch.
func (s *VectorStoreFileBatchesService) Create(ctx context.Context, vectorStoreID string, fileIDs []string) (*VectorStoreFileBatch, error) {
	body := map[string][]string{"file_ids": fileIDs}

	var result VectorStoreFileBatch
	path := "/v1/vector_stores/" + encodePath(vectorStoreID) + "/file_batches"
	if err := s.client.request(ctx, http.MethodPost, path, body, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// Retrieve reads a batch.
func (s *VectorStoreFileBatchesService) Retrieve(ctx context.Context, vectorStoreID, batchID string) (*VectorStoreFileBatch, error) {
	var result VectorStoreFileBatch
	path := "/v1/vector_stores/" + encodePath(vectorStoreID) + "/file_batches/" + encodePath(batchID)
	if err := s.client.request(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// Cancel stops a batch.
func (s *VectorStoreFileBatchesService) Cancel(ctx context.Context, vectorStoreID, batchID string) (*VectorStoreFileBatch, error) {
	var result VectorStoreFileBatch
	path := "/v1/vector_stores/" + encodePath(vectorStoreID) + "/file_batches/" + encodePath(batchID) + "/cancel"
	if err := s.client.request(ctx, http.MethodPost, path, nil, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// RagService searches your own documents by meaning.
type RagService struct {
	client *Client

	Documents *RagDocumentsService
}

func newRagService(c *Client) *RagService {
	return &RagService{client: c, Documents: &RagDocumentsService{client: c}}
}

// RagSearchRequest asks a question of your documents.
type RagSearchRequest struct {
	Query string `json:"query"`
	// RagID picks the base to search — the "vs_..." id from VectorStores.
	// Leave it empty and the search runs across every document on the account.
	// Mind the name: the API ignores vector_store_id here, so sending that
	// silently searches everything instead of the base you meant.
	RagID string `json:"rag_id,omitempty"`
	// TopK is how many passages to return.
	TopK int `json:"top_k,omitempty"`
}

// RagSearchResponse carries the passages that matched.
type RagSearchResponse struct {
	Query   string   `json:"query"`
	Results []RagHit `json:"results"`
}

// RagHit is one matching passage.
type RagHit struct {
	// Score says how close the passage is to the query. Higher is closer.
	Score      float64 `json:"score"`
	DocumentID string  `json:"document_id"`
	// Source is the file the passage came from.
	Source     string                     `json:"source,omitempty"`
	ChunkIndex int                        `json:"chunk_index"`
	Text       string                     `json:"text"`
	Metadata   map[string]json.RawMessage `json:"metadata,omitempty"`
}

// RagBase is one knowledge base, in the HINOW shape.
type RagBase struct {
	ID          string `json:"id"`
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
	CreatedAt   int64  `json:"created_at,omitempty"`
}

// RagList is a page of bases.
type RagList struct {
	Data []RagBase `json:"data"`
}

// RagDocument is text indexed directly.
type RagDocument struct {
	ID     string `json:"id"`
	RagID  string `json:"rag_id,omitempty"`
	Chunks int    `json:"chunks,omitempty"`
}

// Search finds the passages that answer a question.
func (s *RagService) Search(ctx context.Context, req *RagSearchRequest) (*RagSearchResponse, error) {
	if req == nil || req.Query == "" {
		return nil, fmt.Errorf("hinow: a RAG search needs a Query")
	}

	var result RagSearchResponse
	if err := s.client.request(ctx, http.MethodPost, "/v1/rag/search", req, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// List returns the bases, in the HINOW shape. VectorStores.List is the OpenAI
// one.
func (s *RagService) List(ctx context.Context) (*RagList, error) {
	var result RagList
	if err := s.client.request(ctx, http.MethodGet, "/v1/rag/rags", nil, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// Create makes a base.
func (s *RagService) Create(ctx context.Context, name, description string) (*RagBase, error) {
	body := map[string]string{"name": name}
	if description != "" {
		body["description"] = description
	}

	var result RagBase
	if err := s.client.request(ctx, http.MethodPost, "/v1/rag/rags", body, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// Retrieve reads a base.
func (s *RagService) Retrieve(ctx context.Context, ragID string) (*RagBase, error) {
	var result RagBase
	path := "/v1/rag/rags/" + encodePath(ragID)
	if err := s.client.request(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// Delete removes a base.
func (s *RagService) Delete(ctx context.Context, ragID string) (*DeletionStatus, error) {
	var result DeletionStatus
	path := "/v1/rag/rags/" + encodePath(ragID)
	if err := s.client.request(ctx, http.MethodDelete, path, nil, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// RagDocumentsService indexes text without uploading a file first.
type RagDocumentsService struct {
	client *Client
}

// Create indexes a piece of text.
func (s *RagDocumentsService) Create(ctx context.Context, content, ragID string) (*RagDocument, error) {
	body := map[string]string{"content": content}
	if ragID != "" {
		body["rag_id"] = ragID
	}

	var result RagDocument
	if err := s.client.request(ctx, http.MethodPost, "/v1/rag/documents", body, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// Delete removes an indexed document.
func (s *RagDocumentsService) Delete(ctx context.Context, documentID string) (*DeletionStatus, error) {
	var result DeletionStatus
	path := "/v1/rag/documents/" + encodePath(documentID)
	if err := s.client.request(ctx, http.MethodDelete, path, nil, &result); err != nil {
		return nil, err
	}

	return &result, nil
}
