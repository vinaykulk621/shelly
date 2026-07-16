package requests

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/viper"
	"google.golang.org/genai"
)

func GeminiResponse(prompt string) {

	modelName := viper.Get("gemini.model")
	geminiModel, ok := modelName.(string)
	if !ok {
		log.Fatal("failed to get gemini apiKey from shelly.conf, please check")
	}

	apiKey := viper.Get("gemini.api_key")
	geminiApiKey := apiKey.(string)
	if !ok {
		log.Fatal("failed to get gemini model name from shelly.conf, please check")
	}
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  geminiApiKey,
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
		geminiModel,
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

	avlModels := make(map[int]string)
	for i, m := range models.Items {
		fmt.Printf("%d --> %s", i+1, m.Name)
		avlModels[i+1] = m.Name
	}

	fmt.Print("\n\nwhich one of these models should be selected as default model?")
	fmt.Printf("Enter number(%d-%d):\t", 1, len(avlModels))
	scanner := bufio.NewScanner(os.Stdin)

	var input string
	if scanner.Scan() {
		input = scanner.Text()
		input = strings.TrimSpace(input)
	}

	modelIndx, err := strconv.Atoi(input)
	if err != nil {
		log.Fatalf("expected valid number between 1-%d, got: %s", len(avlModels), input)
	}
	viper.Set("gemini.model", avlModels[modelIndx])
}
