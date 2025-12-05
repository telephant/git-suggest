// sgit.go
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/joho/godotenv"
	openai "github.com/sashabaranov/go-openai"
)

const MAX_DIFF_LINES = 1000

// model
func generateCommitMessage(diff string) string {
	fmt.Println("generating commit message", diff)
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	apiKey := os.Getenv("OPENAI_API_KEY")
	baseURL := os.Getenv("OPENAI_BASE_URL")
	model := os.Getenv("OPENAI_MODEL")

	fmt.Println("apiKey", apiKey)
	fmt.Println("baseURL", baseURL)
	fmt.Println("model", model)

	if apiKey == "" {
		log.Fatal("OPENAI_API_KEY is not set")
	}

	config := openai.DefaultConfig(apiKey)
	config.BaseURL = baseURL

	client := openai.NewClientWithConfig(config)

	prompt := ""

	lines := strings.Split(diff, "\n")
	if len(lines) > MAX_DIFF_LINES {
		fmt.Println("diff is too large, only sending file names and changes types")
		// diff is too large, only send file names and changes types
		files, err := getStagedFilesSummary()
		if err != nil {
			log.Fatal("Error getting staged files summary")
		}
		prompt = fmt.Sprintf(`
		Generate a concise, single-line Git commit message in English based on the following staged files:
		Use action verbs like "Add", "Fix", "Update", "Remove", "Refactor", etc.
		Do not use vague phrases like "recent changes" or "misc updates".

		Files:
		%s

		Return only the commit message, no other text or formatting.
		`, files)
	} else {
		fmt.Println("diff is small, sending complete diff")
		// diff is small, send complete diff
		prompt = fmt.Sprintf(`
		Generate a concise, single-line Git commit message in English based on the following staged changes.
		Use action verbs like "Add", "Fix", "Update", "Remove", "Refactor", etc.
		Do not use vague phrases like "recent changes" or "misc updates".

		Changes:
		%s

		Return only the commit message, no other text or formatting.
		`, diff)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	resp, err := client.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
		Model: model,
		Messages: []openai.ChatCompletionMessage{
			{Role: "user", Content: prompt},
		},
		Temperature: 0.2,
	})
	fmt.Println("resp", resp)
	if err != nil {
		log.Fatalf("OpenAI API error: %v", err)
	}

	message := strings.TrimSpace(resp.Choices[0].Message.Content)

	return message
}

// git diff --cached
func getStagedDiff() (string, error) {
	cmd := exec.Command("git", "diff", "--cached")

	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func getStagedFilesSummary() (string, error) {
	cmd := exec.Command("git", "diff", "--name-status", "--cached")
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// handle hook
func handleHook(commitFile string) error {
	diff, err := getStagedDiff()
	if err != nil {
		return err
	}
	if diff == "" {
		return nil // no staged changes
	}

	msg := generateCommitMessage(diff)

	// read original commit message
	content, err := os.ReadFile(commitFile)
	if err != nil {
		return err
	}

	// write AI suggestion to commit message file
	newContent := fmt.Sprintf("%s\n\n%s", msg, string(content))
	return os.WriteFile(commitFile, []byte(newContent), os.ModePerm)
}

func main() {
	args := os.Args
	if len(args) > 1 && args[1] == "--hook" && len(args) > 2 {
		commitFile := args[2]
		err := handleHook(commitFile)
		if err != nil {
			fmt.Println("git-suggest hook error:", err)
			os.Exit(1)
		}
	} else {
		fmt.Println("git-suggest: CLI usage or future commands")
	}
}
