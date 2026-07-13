/*
Copyright © 2026 vinakulk<kulkarnivinay621@gmail.com>
*/
package cmd

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"os"
	"path"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	requests "github.com/vinaykulk621/shelly/internal/request"
)

var cfgFile string

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "shelly",
	Short: "AI in terminal",
	Long:  "AI in terminal",
	// Uncomment the following line if your bare application
	// has an action associated with it:
	PreRunE: func(cmd *cobra.Command, args []string) error {
		return initializeConfig(cmd)
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		var (
			question  string
			pipeInput string
		)

		stat, err := os.Stdin.Stat()
		if err != nil {
			panic(err)
		}

		// Check if stdin is NOT a character device (i.e., it is piped)
		if (stat.Mode() & os.ModeCharDevice) == 0 {
			// Data is piped in. Read it.
			// If the pipe is empty, scanner.Scan() will just return false immediately.
			scanner := bufio.NewScanner(os.Stdin)
			for scanner.Scan() {
				pipeInput = scanner.Text()
			}
		}

		if len(args) == 0 {
			return cmd.Help()
		}
		if len(args) > 0 {
			question = strings.Join(args, " ")
		}

		prompt := fmt.Sprintf("PipedData: %s\n\nUserQuestion: %s", pipeInput, question)

		_, ok := os.LookupEnv("ANTHROPIC_API_KEY")
		if ok {
			requests.AnthropicResponse(prompt)
			return nil
		}

		_, ok = os.LookupEnv("OPENAI_API_KEY")
		if ok {
			requests.OAIResponse(prompt)
			return nil
		}

		_, ok = os.LookupEnv("GEMINI_API_KEY")
		if ok {
			requests.GeminiResponse(prompt)
			return nil
		}

		fmt.Println("No Anthropic/OpenAI/Gemini API key found. Please set `ANTHROPIC_API_KEY` or `OPENAI_API_KEY` or `GEMINI_API_KEY` in your environment.")

		return nil
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.shelly/shelly.toml)")
}

func initializeConfig(cmd *cobra.Command) error {
	viper.SetEnvPrefix("SHELLY")
	viper.AutomaticEnv()

	home, err := os.UserHomeDir()
	cobra.CheckErr(err)

	if cfgFile != "" {
		// Use config file from the flag.
		viper.SetConfigFile(cfgFile)
	} else {
		// Search for a config file with the name "config" (without extension).
		viper.AddConfigPath(path.Join(home, ".shelly"))
		viper.SetConfigName("shelly")
		viper.SetConfigType("toml")
	}

	if err := viper.ReadInConfig(); err != nil {
		// It's okay if the config file doesn't exist.
		var configFileNotFoundError viper.ConfigFileNotFoundError
		if errors.As(err, &configFileNotFoundError) {

			err = os.Mkdir(path.Join(home, ".shelly"), 0755)
			if err != nil {
				return err
			}
			viper.SetConfigType("toml")
			viper.AddConfigPath(path.Join(home, ".shelly"))
			viper.SetConfigName("shelly")
			viper.SetConfigType("toml")

			fmt.Print("Supported LLM providers: Anthropic, Openai, Gemini.\n\n")

			getApiKeyAndModel("anthropic", "https://platform.claude.com/docs/en/api/admin/api_keys/retrieve", requests.ListAnthropicModels)
			getApiKeyAndModel("openai", "https://platform.openai.com/api-keys", requests.ListOpenAIModels)
			getApiKeyAndModel("gemini", "https://ai.google.dev/gemini-api/docs/api-key", requests.ListGeminiModels)

			configPath := path.Join(home, ".shelly", "shelly.toml")
			if err = viper.WriteConfigAs(configPath); err != nil {
				return err
			}

			if err := viper.ReadInConfig(); err != nil {
				return err
			}

		} else {
			return err
		}
	}

	// This is the magic that makes the flag values available through Viper.
	// It binds the full flag set of the command passed in.
	err = viper.BindPFlags(cmd.Flags())
	if err != nil {
		return err
	}

	return nil
}

// get API key, list available models set default model per provider,
// if apiKey is present
func getApiKeyAndModel(provider, url string, fn func(string)) {

	fmt.Printf("Provider: %s\n", provider)
	fmt.Printf("Get your API Key: %s\n", url)
	fmt.Println("Simply press enter if you don't have any apiKey")
	fmt.Printf("%s:\t", provider)
	scanner := bufio.NewReader(os.Stdin)

	apiKey, err := scanner.ReadString('\n')
	if err != nil {
		log.Fatal(err)
	}
	apiKey = strings.TrimSpace(apiKey)
	if apiKey != "" {
		key := fmt.Sprintf("%s.api_key", provider)
		viper.Set(key, apiKey)
		fn(apiKey)
	}

	fmt.Println()
	fmt.Println()
	fmt.Println()
	fmt.Println()
}
