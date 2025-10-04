package integration

import (
	"context"
	"fmt"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

type GeminiClient struct {
	client *genai.GenerativeModel
}

func NewGeminiClient(apiKey string) (*GeminiClient, error) {
	ctx := context.Background()
	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return nil, err
	}
	model := client.GenerativeModel("gemini-2.5-flash-lite")
	return &GeminiClient{client: model}, nil
}

func (gc *GeminiClient) GenerateSummary(ctx context.Context, text string) (string, error) {
	prompt := fmt.Sprintf("Buatkan ringkasan cerdas dari teks berikut dalam 1-3 paragraf:\n\n%s", text)
	resp, err := gc.client.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return "", err
	}

	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		return "", fmt.Errorf("tidak ada konten yang dihasilkan oleh AI")
	}

	summary := resp.Candidates[0].Content.Parts[0].(genai.Text)
	return string(summary), nil
}

func (gc *GeminiClient) Close() {

}
