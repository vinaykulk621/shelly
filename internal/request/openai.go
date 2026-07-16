package requests

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"github.com/openai/openai-go/v3/responses"
	"github.com/spf13/viper"
)

func OAIResponse(prompt string) {

	ctx := context.Background()

	apiKey := viper.Get("openai.api_key")
	oaiApiKey, ok := apiKey.(string)
	if !ok {
		log.Fatal("failed to get openai apiKey from shelly.conf, please check")
	}

	modelName := viper.Get("openai.model")
	oaiModel, ok := modelName.(string)
	if !ok {
		log.Fatal("failed to get openai model name from shelly.conf, please check")
	}
	client := openai.NewClient(option.WithAPIKey(oaiApiKey))

	stream := client.Responses.NewStreaming(ctx, responses.ResponseNewParams{
		Model:        openai.ChatModel(oaiModel),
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

	if err := pager.Err(); err != nil {
		log.Fatal(err)
	}

	fmt.Print("Available models:\n\n")
	cnt := 1
	models := make(map[int]string)
	for pager.Next() {
		model := pager.Current()
		fmt.Printf("%d --> %s", cnt, model.ID)
		models[cnt] = model.ID
		cnt += 1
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
	viper.Set("openai.model", models[modelIndx])
}
