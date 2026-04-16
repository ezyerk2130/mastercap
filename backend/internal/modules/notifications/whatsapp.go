package notifications

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/rs/zerolog/log"
)

const metaGraphAPIBase = "https://graph.facebook.com/v18.0"

// WhatsAppClient sends messages via the Meta Cloud API.
type WhatsAppClient struct {
	token         string
	phoneNumberID string
	httpClient    *http.Client
}

// NewWhatsAppClient creates a WhatsAppClient with the given credentials.
func NewWhatsAppClient(token, phoneNumberID string) *WhatsAppClient {
	return &WhatsAppClient{
		token:         token,
		phoneNumberID: phoneNumberID,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// SendTextMessage sends a plain text message to the given phone number.
func (w *WhatsAppClient) SendTextMessage(ctx context.Context, to, message string) error {
	payload := map[string]interface{}{
		"messaging_product": "whatsapp",
		"recipient_type":    "individual",
		"to":                to,
		"type":              "text",
		"text": map[string]interface{}{
			"preview_url": false,
			"body":        message,
		},
	}

	return w.sendRequest(ctx, payload)
}

// SendDocumentMessage sends a document (by URL) with a caption.
func (w *WhatsAppClient) SendDocumentMessage(ctx context.Context, to, documentURL, caption string) error {
	payload := map[string]interface{}{
		"messaging_product": "whatsapp",
		"recipient_type":    "individual",
		"to":                to,
		"type":              "document",
		"document": map[string]interface{}{
			"link":    documentURL,
			"caption": caption,
		},
	}

	return w.sendRequest(ctx, payload)
}

// sendRequest posts a JSON payload to the Meta messages endpoint.
func (w *WhatsAppClient) sendRequest(ctx context.Context, payload interface{}) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("whatsapp: marshal payload: %w", err)
	}

	url := fmt.Sprintf("%s/%s/messages", metaGraphAPIBase, w.phoneNumberID)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("whatsapp: create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+w.token)

	resp, err := w.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("whatsapp: send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		respBody, _ := io.ReadAll(resp.Body)
		log.Error().
			Int("status", resp.StatusCode).
			Str("body", string(respBody)).
			Msg("whatsapp: API error response")
		return fmt.Errorf("whatsapp: API returned status %d: %s", resp.StatusCode, string(respBody))
	}

	return nil
}

// ParseIncomingMessage parses a Meta webhook payload and extracts the command.
// Returns nil if the payload does not contain a text message.
func ParseIncomingMessage(body []byte) (*WhatsAppCommand, error) {
	var webhook struct {
		Entry []struct {
			Changes []struct {
				Value struct {
					Messages []struct {
						From string `json:"from"`
						Text struct {
							Body string `json:"body"`
						} `json:"text"`
						Type string `json:"type"`
					} `json:"messages"`
				} `json:"value"`
			} `json:"changes"`
		} `json:"entry"`
	}

	if err := json.Unmarshal(body, &webhook); err != nil {
		return nil, fmt.Errorf("whatsapp: parse webhook: %w", err)
	}

	// Extract the first text message from the payload.
	for _, entry := range webhook.Entry {
		for _, change := range entry.Changes {
			for _, msg := range change.Value.Messages {
				if msg.Type != "text" {
					continue
				}

				text := strings.TrimSpace(msg.Text.Body)
				if text == "" {
					continue
				}

				cmd := &WhatsAppCommand{
					From: msg.From,
				}

				// Split into command and arguments.
				parts := strings.SplitN(text, " ", 2)
				command := strings.ToLower(parts[0])

				if !strings.HasPrefix(command, "/") {
					// Not a command; treat entire text as /help.
					cmd.Command = CmdHelp
					cmd.Args = text
					return cmd, nil
				}

				cmd.Command = command
				if len(parts) > 1 {
					cmd.Args = strings.TrimSpace(parts[1])
				}

				return cmd, nil
			}
		}
	}

	return nil, nil
}
