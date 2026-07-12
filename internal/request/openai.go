package requests

import (
	"context"
	"fmt"
	"log"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"github.com/openai/openai-go/v3/responses"
)

func OAIResponse(prompt string) {

	ctx := context.Background()

	client := openai.NewClient()

	stream := client.Responses.NewStreaming(ctx, responses.ResponseNewParams{
		Model:        openai.ChatModelGPT5_2,
		Instructions: openai.String(systemPrompt()),
		Input: responses.ResponseNewParamsInputUnion{
			OfString: openai.String(prompt),
		},
	})

	for stream.Next() {
		event := stream.Current()
		fmt.Print(event.Delta)
	}

	if stream.Err() != nil {
		panic(stream.Err())
	}
}

func ListOpenAIModels(apiKey string) {
	client := openai.NewClient(
		option.WithAPIKey(apiKey),
	)

	pager := client.Models.ListAutoPaging(context.Background())

	cnt := 1
	for pager.Next() {
		model := pager.Current()
		fmt.Printf("%d --> %s", cnt, model.ID)
		cnt += 1
	}

	log.Fatal(pager.Err())
}
