package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

func main() {
	err := godotenv.Load()

	if err != nil {
		log.Fatal(err)
	}

	client := openai.NewClient(
		option.WithHeader("x-opencode-session", "agent-by-go-001"), // Go 网关必填：会话 ID，同一会话保持不变
		option.WithHeader("User-Agent", "AgentByGo/1.0"),           // 文档建议：标识自己的客户端
	)

	var messages []openai.ChatCompletionMessageParamUnion = make([]openai.ChatCompletionMessageParamUnion, 0, 512)

	messages = append(messages, openai.SystemMessage("你是简洁的中文助手"))

	prompt := bufio.NewScanner(os.Stdin)

	fmt.Print("Prompt: ")

	for prompt.Scan() {
		messages = append(messages, openai.UserMessage(prompt.Text()))

		resp, err := client.Chat.Completions.New(context.Background(), openai.ChatCompletionNewParams{
			Model:    "deepseek-v4.1-flash",
			Messages: messages,
		})

		if err != nil {
			log.Printf("ERROR: %v", err)
			messages = messages[:len(messages)-1]
		} else if resp.Choices == nil {
			log.Printf("ERROR: %v", errors.New("llm返回字符串为空"))
			messages = messages[:len(messages)-1]
		} else {
			content := resp.Choices[0].Message.Content
			fmt.Printf("Agent: %v\n", content)
			messages = append(messages, openai.AssistantMessage(content))
		}
		fmt.Print("Prompt: ")
	}
	if err := prompt.Err(); err != nil {
		log.Fatalf("ERROR: %v\n", err)
	}
}
