package requests

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
	"github.com/spf13/viper"
)

func AnthropicResponse(prompt string) {
	apiKey := viper.Get("anthropic.api_key")
	antApiKey, ok := apiKey.(string)
	if !ok {
		log.Fatal("failed to get anthropic apiKey from shelly.conf, please check")
	}

	client := anthropic.NewClient(option.WithAPIKey(antApiKey))
	modelName := viper.Get("anthropic.model")
	antModel, ok := modelName.(string)
	if !ok {
		log.Fatal("failed to get anthropic model name from shelly.conf, please check")
	}

	stream := client.Messages.NewStreaming(context.TODO(), anthropic.MessageNewParams{
		Model:     anthropic.Model(antModel),
		MaxTokens: 256,
		System: []anthropic.TextBlockParam{
			{Text: systemPrompt()},
		},
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(prompt)),
		},
	})

	for stream.Next() {
		event := stream.Current()
		switch eventVariant := event.AsAny().(type) {
		case anthropic.ContentBlockDeltaEvent:
			switch deltaVariant := eventVariant.Delta.AsAny().(type) {
			case anthropic.TextDelta:
				fmt.Print(deltaVariant.Text)
			}
		}
	}
	if err := stream.Err(); err != nil {
		log.Fatal(err)
	}
}

func ListAnthropicModels(apiKey string) {
	client := anthropic.NewClient(option.WithAPIKey(apiKey))

	ctx := context.Background()

	page, err := client.Models.List(ctx, anthropic.ModelListParams{})
	if err != nil {
		log.Fatalf("failed to list models, err: %v", err)
	}

	models := make(map[int]string)
	for i, model := range page.Data {
		fmt.Printf("%d --> %s", i+1, model.ID)
		models[i+1] = model.ID
	}

	fmt.Print("\n\nwhich one of these models should be selected as default model?")
	fmt.Printf("Enter number(%d-%d):\t", 1, len(models))
	scanner := bufio.NewScanner(os.Stdin)

	var input string
	if scanner.Scan() {
		input = scanner.Text()
		input = strings.TrimSpace(input)
	}

	modelIndx, err := strconv.Atoi(input)
	if err != nil {
		log.Fatalf("expected valid number between 1-%d, got: %s", len(models), input)
	}
	viper.Set("anthropic.model", models[modelIndx])
}
