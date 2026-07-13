package requests

import (
	"context"
	"fmt"
	"log"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

func AnthropicResponse(prompt string) {
	client := anthropic.NewClient()

	stream := client.Messages.NewStreaming(context.TODO(), anthropic.MessageNewParams{
		Model:     anthropic.ModelClaudeOpus4_6,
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

	for i, model := range page.Data {
		fmt.Printf("%d --> %s", i+1, model.ID)
	}
}
