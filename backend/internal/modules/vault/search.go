package vault

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/rs/zerolog/log"
)

// SearchClient wraps a Typesense HTTP client for document indexing and search.
type SearchClient struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

// SearchResult holds the result of a Typesense search query.
type SearchResult struct {
	Hits       []SearchHit `json:"hits"`
	Found      int         `json:"found"`
	Page       int         `json:"page"`
	TotalPages int         `json:"total_pages"`
}

// SearchHit represents a single search result entry.
type SearchHit struct {
	DocumentID   string   `json:"document_id"`
	Title        string   `json:"title"`
	DocumentType string   `json:"document_type"`
	Highlights   []string `json:"highlights"`
	Score        float64  `json:"score"`
}

// NewSearchClient creates a new Typesense search client.
func NewSearchClient(host, apiKey string) *SearchClient {
	return &SearchClient{
		baseURL: fmt.Sprintf("http://%s:8108", host),
		apiKey:  apiKey,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// collectionSchema is the Typesense collection schema for documents.
var collectionSchema = map[string]interface{}{
	"name": "documents",
	"fields": []map[string]interface{}{
		{"name": "id", "type": "string"},
		{"name": "org_id", "type": "string", "facet": true},
		{"name": "title", "type": "string"},
		{"name": "document_type", "type": "string", "facet": true},
		{"name": "ocr_text", "type": "string"},
		{"name": "created_at", "type": "int64", "sort": true},
	},
}

// doRequest executes an HTTP request against the Typesense API.
func (sc *SearchClient) doRequest(ctx context.Context, method, path string, body interface{}) (*http.Response, error) {
	var bodyReader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("typesense: failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, method, sc.baseURL+path, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("typesense: failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-TYPESENSE-API-KEY", sc.apiKey)

	return sc.httpClient.Do(req)
}

// EnsureCollection creates the "documents" collection if it does not already exist.
func (sc *SearchClient) EnsureCollection(ctx context.Context) error {
	// Check if collection exists
	resp, err := sc.doRequest(ctx, http.MethodGet, "/collections/documents", nil)
	if err != nil {
		return fmt.Errorf("typesense: failed to check collection: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		log.Debug().Msg("typesense: documents collection already exists")
		return nil
	}

	// Create collection
	resp, err = sc.doRequest(ctx, http.MethodPost, "/collections", collectionSchema)
	if err != nil {
		return fmt.Errorf("typesense: failed to create collection: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("typesense: failed to create collection, status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	log.Info().Msg("typesense: documents collection created")
	return nil
}

// typesenseDoc represents a document record in the Typesense index.
type typesenseDoc struct {
	ID           string `json:"id"`
	OrgID        string `json:"org_id"`
	Title        string `json:"title"`
	DocumentType string `json:"document_type"`
	OCRText      string `json:"ocr_text"`
	CreatedAt    int64  `json:"created_at"`
}

// IndexDocument upserts a document into the Typesense index.
func (sc *SearchClient) IndexDocument(ctx context.Context, doc Document) error {
	ocrText := ""
	if doc.OCRText != nil {
		ocrText = *doc.OCRText
	}

	tsDoc := typesenseDoc{
		ID:           doc.ID.String(),
		OrgID:        doc.OrgID.String(),
		Title:        doc.Title,
		DocumentType: doc.DocumentType,
		OCRText:      ocrText,
		CreatedAt:    doc.CreatedAt.Unix(),
	}

	resp, err := sc.doRequest(ctx, http.MethodPost, "/collections/documents/documents?action=upsert", tsDoc)
	if err != nil {
		return fmt.Errorf("typesense: failed to index document: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("typesense: failed to index document, status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	log.Debug().Str("document_id", doc.ID.String()).Msg("typesense: document indexed")
	return nil
}

// DeleteDocument removes a document from the Typesense index.
func (sc *SearchClient) DeleteDocument(ctx context.Context, docID string) error {
	resp, err := sc.doRequest(ctx, http.MethodDelete, "/collections/documents/documents/"+docID, nil)
	if err != nil {
		return fmt.Errorf("typesense: failed to delete document: %w", err)
	}
	defer resp.Body.Close()

	// 404 is acceptable — the document may not have been indexed yet.
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNotFound {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("typesense: failed to delete document, status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	log.Debug().Str("document_id", docID).Msg("typesense: document deleted from index")
	return nil
}

// typesenseSearchResponse represents the raw Typesense search response.
type typesenseSearchResponse struct {
	Found int `json:"found"`
	Hits  []struct {
		Document   typesenseDoc `json:"document"`
		Highlights []struct {
			Field   string `json:"field"`
			Snippet string `json:"snippet"`
		} `json:"highlights"`
		TextMatchInfo struct {
			Score float64 `json:"score,omitempty"`
		} `json:"text_match_info"`
	} `json:"hits"`
	Page int `json:"page"`
}

// Search performs a multi-field search on the documents collection with org_id filtering.
func (sc *SearchClient) Search(ctx context.Context, query, orgID string, filters map[string]string, page, perPage int) (*SearchResult, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 20
	}

	// Build filter string: always filter by org_id
	filterParts := []string{fmt.Sprintf("org_id:=%s", orgID)}
	for k, v := range filters {
		if v != "" {
			filterParts = append(filterParts, fmt.Sprintf("%s:=%s", k, v))
		}
	}

	params := url.Values{}
	params.Set("q", query)
	params.Set("query_by", "title,ocr_text,document_type")
	params.Set("filter_by", strings.Join(filterParts, " && "))
	params.Set("page", strconv.Itoa(page))
	params.Set("per_page", strconv.Itoa(perPage))
	params.Set("sort_by", "created_at:desc")

	path := "/collections/documents/documents/search?" + params.Encode()

	resp, err := sc.doRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, fmt.Errorf("typesense: search request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("typesense: search failed, status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var tsResp typesenseSearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&tsResp); err != nil {
		return nil, fmt.Errorf("typesense: failed to decode search response: %w", err)
	}

	// Convert to our SearchResult type
	hits := make([]SearchHit, 0, len(tsResp.Hits))
	for _, h := range tsResp.Hits {
		var highlights []string
		for _, hl := range h.Highlights {
			if hl.Snippet != "" {
				highlights = append(highlights, hl.Snippet)
			}
		}
		hits = append(hits, SearchHit{
			DocumentID:   h.Document.ID,
			Title:        h.Document.Title,
			DocumentType: h.Document.DocumentType,
			Highlights:   highlights,
			Score:        h.TextMatchInfo.Score,
		})
	}

	totalPages := 0
	if tsResp.Found > 0 && perPage > 0 {
		totalPages = (tsResp.Found + perPage - 1) / perPage
	}

	return &SearchResult{
		Hits:       hits,
		Found:      tsResp.Found,
		Page:       tsResp.Page,
		TotalPages: totalPages,
	}, nil
}
