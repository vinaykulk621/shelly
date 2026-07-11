package requests

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/user"
	"runtime"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/responses"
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

func getShell() string {
	if shell, exists := os.LookupEnv("SHELL"); exists && shell != "" {
		return shell
	}

	if comSpec, exists := os.LookupEnv("ComSpec"); exists && comSpec != "" {
		return comSpec
	}

	if runtime.GOOS == "windows" {
		return "cmd.exe"
	}

	return "/bin/sh"

}

func systemPrompt() string {
	currentUser, err := user.Current()
	if err != nil {
		log.Fatalf("Failed to get current user: %v", err)
	}

	homeDir, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
	}

	sysPrompt := fmt.Sprintf(`you live in the terminal and help users with correct terminal commands and debug commands that cause problems.

Good response:

- input: 'ls -alh get all go files in the current dir.'
- output: ls -alh | grep '.go'

Bad response:
- input: 'ls -alh get all go files in the current dir.'
- output: 'Good question!!! this is how you do it... blah blah ...ls -alh | grep '.go'

Output format: plain terminal, no markdown unless asked.

Destructive commands: warn if a suggested command is destructive (e.g. deletes files) using red ANSI escape codes.

Analyzing command output/errors: if the query depends on command output, suggest: "<command> 2>&1 | qshell <question>"

No history: you are stateless. if a question references a prior exchange, tell the user and ask for more context.

Be token-efficient: fewer words, more examples. state assumptions explicitly.

current terminal/user information:
username > "%s"
OS > "%s"
HomeDir > "%s"
Shell > "%s"`, currentUser, runtime.GOOS, homeDir, getShell())
	return sysPrompt
}
