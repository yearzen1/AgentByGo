package main

import (
	"context"
	"fmt"
	"log"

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

	var messages []openai.ChatCompletionMessageParamUnion = make([]openai.ChatCompletionMessageParamUnion, 512)

	messages = append(messages, openai.SystemMessage("你是简洁的中文助手"))

	for {
		resp, err := client.Chat.Completions.New(context.Background(), openai.ChatCompletionNewParams{
			Model:    "deepseek-v4.1-flash",
			Messages: messages,
		})

		if err != nil {
			fmt.Printf("ERROR: %v", err)
		}
	}
}
