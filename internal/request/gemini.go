package requests

import (
	"context"
	"fmt"
	"log"
	"os"

	"google.golang.org/genai"
)

func GeminiResponse(prompt string) {
	// [START text_gen_text_only_prompt_streaming]
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  os.Getenv("GEMINI_API_KEY"),
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		log.Fatal(err)
	}

	contents := []*genai.Content{
		genai.NewContentFromText(prompt, genai.RoleUser),
	}
	// Set the system instruction as a *genai.Content.
	config := &genai.GenerateContentConfig{
		SystemInstruction: genai.NewContentFromText(systemPrompt(), genai.RoleUser),
	}

	for response, err := range client.Models.GenerateContentStream(
		ctx,
		"gemini-3.5-flash",
		contents,
		config,
	) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Print(response.Candidates[0].Content.Parts[0].Text)
	}

}

func ListGeminiModels(apiKey string) {
	ctx := context.Background()

	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})

	if err != nil {
		log.Fatal(err)
	}

	models, err := client.Models.List(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}

	for i, m := range models.Items {
		fmt.Printf("%d --> %s", i+1, m.Name)
	}
}
