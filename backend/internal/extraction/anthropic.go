package extraction

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"github.com/natrontech/spesr/backend/internal/config"
	"github.com/natrontech/spesr/backend/internal/receipts"
)

// claude reads receipts with the Claude API, which takes PDFs as well
type claude struct {
	client anthropic.Client
	model  string
}

func newAnthropic(cfg *config.Config) *claude {
	opts := []option.RequestOption{option.WithAPIKey(cfg.AIAPIKey)}
	if cfg.AIBaseURL != "" {
		opts = append(opts, option.WithBaseURL(cfg.AIBaseURL))
	}
	return &claude{client: anthropic.NewClient(opts...), model: cfg.AIModel}
}

func (c *claude) extract(ctx context.Context, prompt, contentType string, file []byte, schema map[string]any) (json.RawMessage, usage, error) {
	var receipt anthropic.ContentBlockParamUnion
	if contentType == receipts.TypePDF {
		// Every page costs money, so only the first ones are sent
		pages, err := poppler(ctx, file, "pdftocairo", "-pdf", "-l", maxPages, "-", "-")
		if err != nil {
			return nil, usage{}, err
		}
		receipt = anthropic.NewDocumentBlock(anthropic.Base64PDFSourceParam{Data: base64.StdEncoding.EncodeToString(pages)})
	} else {
		receipt = anthropic.NewImageBlockBase64(contentType, base64.StdEncoding.EncodeToString(file))
	}

	msg, err := c.client.Messages.New(ctx, anthropic.MessageNewParams{
		Model:     c.model,
		MaxTokens: 4096,
		Messages:  []anthropic.MessageParam{anthropic.NewUserMessage(receipt, anthropic.NewTextBlock(prompt))},
		// Copying a few values off a receipt needs little thought
		OutputConfig: anthropic.OutputConfigParam{
			Effort: anthropic.OutputConfigEffortLow,
			Format: anthropic.JSONOutputFormatParam{Schema: schema},
		},
	})
	if err != nil {
		return nil, usage{}, fmt.Errorf("failed to call the Claude API: %w", err)
	}
	used := usage{inputTokens: msg.Usage.InputTokens, outputTokens: msg.Usage.OutputTokens}

	// Anything but a finished answer, like a refusal or a cut-off, holds no complete JSON
	if msg.StopReason != anthropic.StopReasonEndTurn {
		return nil, used, fmt.Errorf("the model stopped with %s", msg.StopReason)
	}
	var text string
	for _, block := range msg.Content {
		if b, ok := block.AsAny().(anthropic.TextBlock); ok {
			text = b.Text
		}
	}
	return json.RawMessage(text), used, nil
}
