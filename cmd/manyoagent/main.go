package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"manyoagent/agent"
	"manyoagent/client"
	"manyoagent/config"
	"manyoagent/model"
	"manyoagent/prompt"
	"manyoagent/react"
	"manyoagent/tool/manager"
	"manyoagent/ui"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	cfg, err := config.Load("config/config.yaml")
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	db, err := gorm.Open(postgres.Open(cfg.Database.DSN), &gorm.Config{})
	if err != nil {
		log.Fatalf("连接数据库失败: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("获取数据库连接失败: %v", err)
	}
	defer sqlDB.Close()

	if err := sqlDB.Ping(); err != nil {
		log.Fatalf("数据库Ping失败: %v", err)
	}

	db.Exec("CREATE EXTENSION IF NOT EXISTS vector")

	if err := db.AutoMigrate(&model.Document{}, &model.Chunk{}); err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}

	db.Exec("CREATE UNIQUE INDEX IF NOT EXISTS idx_documents_hash ON documents (hash) WHERE deleted_at IS NULL")

	registry := manager.NewRegistry(db, &cfg.RAG)

	prompts, err := prompt.Load("prompt/prompt.yaml")
	if err != nil {
		log.Fatal(err)
	}

	llm := client.NewOpenAI(&cfg.Client)

	factory := agent.NewAgentFactory(cfg, llm, prompts, registry)

	agents, err := factory.Build()
	if err != nil {
		log.Fatal(err)
	}

	planner, ok := agents["planner"]
	if !ok {
		log.Fatal("未找到 planner 智能体")
	}

	if cfg.React.MaxIterations <= 0 {
		cfg.React.MaxIterations = 15
	}

	events := make(chan ui.Event, 100)
	defer close(events)

	go func() {
		consumer := &ui.CLIConsumer{}
		for e := range events {
			consumer.OnEvent(e)
		}
	}()

	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("ManyoAgent - 输入消息开始对话，输入 /exit 退出")

	for {
		fmt.Print("\n" + ui.UserTag)
		if !scanner.Scan() {
			break
		}

		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}

		if input == "/exit" || input == "/quit" {
			break
		}

		_, err := react.StreamRun(ctx, planner, input, planner.Tools(), events, cfg.React.MaxIterations)
		if err != nil {
			fmt.Printf("\n错误: %v\n", err)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "\n读取输入失败: %v\n", err)
	}

	fmt.Println("再见")
}
