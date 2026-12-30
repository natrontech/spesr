package extraction

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/natrontech/spesr/backend/internal/config"
	"github.com/natrontech/spesr/backend/internal/receipts"
)

// maxAnswerSize is far more than an answer with six short fields has
const maxAnswerSize = 1 << 20

// openAI reads receipts with an OpenAI-compatible API like Infomaniak's, which only takes images
type openAI struct {
	cfg *config.Config
}

func (o *openAI) extract(ctx context.Context, prompt, contentType string, file []byte, schema map[string]any) (json.RawMessage, usage, error) {
	images := [][]byte{file}
	if contentType == receipts.TypePDF {
		var err error
		images, err = pdfPages(ctx, file)
		if err != nil {
			return nil, usage{}, err
		}
	}

	content := []any{map[string]any{"type": "text", "text": prompt}}
	for _, image := range images {
		url := "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(image)
		content = append(content, map[string]any{"type": "image_url", "image_url": map[string]any{"url": url}})
	}
	payload, err := json.Marshal(map[string]any{
		"model":    o.cfg.AIModel,
		"messages": []any{map[string]any{"role": "user", "content": content}},
		"response_format": map[string]any{
			"type":        "json_schema",
			"json_schema": map[string]any{"name": "receipt", "strict": true, "schema": schema},
		},
	})
	if err != nil {
		return nil, usage{}, fmt.Errorf("failed to encode the request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimSuffix(o.cfg.AIBaseURL, "/")+"/chat/completions", bytes.NewReader(payload))
	if err != nil {
		return nil, usage{}, fmt.Errorf("failed to create the request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+o.cfg.AIAPIKey)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, usage{}, fmt.Errorf("failed to call the AI provider: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, usage{}, fmt.Errorf("the AI provider answered %d", resp.StatusCode)
	}

	var body struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
			FinishReason string `json:"finish_reason"`
		} `json:"choices"`
		Usage struct {
			PromptTokens     int64 `json:"prompt_tokens"`
			CompletionTokens int64 `json:"completion_tokens"`
		} `json:"usage"`
	}
	err = json.NewDecoder(io.LimitReader(resp.Body, maxAnswerSize)).Decode(&body)
	if err != nil {
		return nil, usage{}, fmt.Errorf("failed to decode the AI provider's answer: %w", err)
	}
	used := usage{inputTokens: body.Usage.PromptTokens, outputTokens: body.Usage.CompletionTokens}
	if len(body.Choices) == 0 || body.Choices[0].FinishReason != "stop" {
		return nil, used, errors.New("the model gave no finished answer")
	}
	return json.RawMessage(body.Choices[0].Message.Content), used, nil
}

// pdfPages renders the first pages of a PDF as JPEGs
func pdfPages(ctx context.Context, file []byte) ([][]byte, error) {
	dir, err := os.MkdirTemp("", "receipt-")
	if err != nil {
		return nil, fmt.Errorf("failed to create a folder for the PDF's pages: %w", err)
	}
	defer func() { _ = os.RemoveAll(dir) }()

	_, err = poppler(ctx, file, "pdftoppm", "-jpeg", "-l", maxPages, "-scale-to", "2000", "-", filepath.Join(dir, "page"))
	if err != nil {
		return nil, err
	}

	// Glob sorts the files by name, which pdftoppm numbers in page order
	paths, _ := filepath.Glob(filepath.Join(dir, "page*"))
	pages := make([][]byte, len(paths))
	for i, path := range paths {
		pages[i], err = os.ReadFile(path) // #nosec G304 -- pdftoppm just wrote this file
		if err != nil {
			return nil, fmt.Errorf("failed to read a page of the PDF: %w", err)
		}
	}
	return pages, nil
}
