// Command llmcheck verifies that the configured LLM (provider + model + key
// from .env) can communicate end-to-end, using the project's own llm package.
//
// It searches upward from the current directory for a .env file so it works
// regardless of which directory you run it from.
package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/joho/godotenv"

	"ai-coding-agent/services/agent/internal/llm"
	"ai-coding-agent/services/agent/internal/react"
)

func main() {
	loadEnvUpward()

	provider := os.Getenv("LLM_PROVIDER")
	apiKey := os.Getenv("LLM_API_KEY")
	model := os.Getenv("LLM_MODEL")

	if apiKey == "" {
		fmt.Println("错误：未配置 LLM_API_KEY（请确认仓库根目录的 .env 存在且含 LLM_API_KEY）")
		os.Exit(1)
	}
	masked := apiKey
	if len(masked) > 8 {
		masked = masked[:4] + "****" + masked[len(masked)-4:]
	}
	fmt.Printf("配置：provider=%s  model=%s  key=%s\n", provider, model, masked)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client, err := llm.New(ctx, provider, apiKey, model)
	if err != nil {
		fmt.Printf("创建客户端失败：%v\n", err)
		os.Exit(1)
	}

	msgs := []react.Message{
		{Role: "system", Content: "You are a helpful assistant. Reply concisely."},
		{Role: "user", Content: "用一句话证明你能正常通信，并说出你是什么模型。"},
	}

	start := time.Now()
	reply, err := client.Chat(ctx, msgs)
	elapsed := time.Since(start)
	if err != nil {
		fmt.Printf("通信失败（耗时 %v）：%v\n", elapsed, err)
		os.Exit(1)
	}
	fmt.Printf("通信成功（耗时 %v）\n模型回复：\n%s\n", elapsed, reply)
}

// loadEnvUpward loads the first .env found by walking up from the current dir.
func loadEnvUpward() {
	dir, err := os.Getwd()
	if err != nil {
		return
	}
	for {
		candidate := filepath.Join(dir, ".env")
		if _, err := os.Stat(candidate); err == nil {
			_ = godotenv.Load(candidate)
			return
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return
		}
		dir = parent
	}
}
