package agentic

import (
	"context"
	"fmt"
	"log"

	"cloud.google.com/go/vertexai/genai"
)

// VertexClient interacts with Google Vertex AI / Gemini.
// This will take coordinate data from S&box and power autonomous 3D NPCs or evaluate game theory risk.
type VertexClient struct {
	ProjectID string
	Region    string
	Client    *genai.Client
}

// ConnectAI initializes the Google Cloud AI client using Application Default Credentials.
func ConnectAI(projectID, region string) (*VertexClient, error) {
	ctx := context.Background()
	
	// This automatically searches for GOOGLE_APPLICATION_CREDENTIALS 
	// or authenticated gcloud CLI sessions on your Windows host.
	client, err := genai.NewClient(ctx, projectID, region)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Vertex AI: %v", err)
	}

	green := "\033[32m"
	reset := "\033[0m"
	fmt.Printf("%s[SMOD INTEL]: Level 2 Agentic Node Connected. Vertex Client Online.%s\n", green, reset)

	return &VertexClient{
		ProjectID: projectID,
		Region:    region,
		Client:    client,
	}, nil
}

// PromptSandbot runs a basic generative AI query against Gemini.
func (v *VertexClient) PromptSandbot(prompt string) (string, error) {
	ctx := context.Background()
	// Using standard Gemini 1.5 Pro
	model := v.Client.GenerativeModel("gemini-1.5-pro-preview-0409")

	resp, err := model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return "", fmt.Errorf("agentic logic failure: %v", err)
	}

	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		return "", fmt.Errorf("agentic silence: no response from AI")
	}

	if textPart, ok := resp.Candidates[0].Content.Parts[0].(genai.Text); ok {
		return string(textPart), nil
	}

	return "Invalid block format received", nil
}
