# ManyoAgent

[English](README.md) | **中文**

一个轻量、可扩展的多智能体 Go 框架，基于 LLM 驱动，内置 ReAct（推理 + 行动）循环。

## 特性

- **多智能体架构** — 通过 YAML 配置定义多个专业智能体（coder、planner 等）
- **智能体即工具** — 任何智能体可作为其他智能体的工具使用，实现层级任务委派
- **ReAct 循环** — 内置推理与行动循环，支持流式和非流式两种模式
- **可插拔工具体系** — 简洁的 `Tool` 接口，内置 shell、文件读写、天气查询、地理定位等工具
- **OpenAI 兼容客户端** — 支持任意 OpenAI 兼容的 API 端点
- **YAML 驱动配置** — 智能体、工具、提示词均可通过配置文件修改，无需改代码
- **对话记忆** — 自动管理对话历史，支持可配置的最大消息数

## 项目结构

```
manyoagent/
├── main.go                 # 程序入口
├── agent/                  # 核心智能体、工厂、智能体即工具
│   ├── agent.go            # Agent 结构体：记忆、工具、LLM 绑定
│   ├── as_tool.go          # 让 Agent 满足 tool.Tool 接口
│   └── factory.go          # 根据 YAML 配置构建智能体
├── client/                 # LLM 客户端抽象
│   ├── client.go           # LLMClient 接口与 StreamHandler 类型
│   └── openai.go           # OpenAI 兼容客户端实现
├── config/                 # 配置加载
│   ├── config.go           # 配置结构体与 YAML 加载器
│   └── config.yaml         # 运行时配置（已 gitignore）
├── content/                # 核心数据类型
│   ├── memory.go           # 对话记忆（带历史裁剪）
│   ├── message.go          # 消息类型（system/user/assistant/tool）
│   ├── response.go         # LLM 响应（文本 + 工具调用）
│   └── toolcall.go         # 工具调用表示
├── prompt/                 # 提示词模板管理
│   ├── prompt.go           # 提示词加载器与模板结构体
│   └── prompt.yaml         # 基础提示词与领域提示词模板
├── react/                  # ReAct 循环引擎
│   └── react.go            # 流式与非流式 ReAct 执行
├── tool/                   # 工具接口与内置工具
│   ├── tool.go             # Tool 接口定义
│   ├── shell.go            # Shell 命令执行
│   ├── read_file.go        # 文件读取
│   ├── write_file.go       # 文件写入
│   ├── weather.go          # 天气查询（wttr.in）
│   ├── location.go         # IP 地理定位（ip-api.com）
│   └── toolkit/            # 工具注册与管理
│       ├── manager.go      # ToolManager：命名工具查找
│       └── registry.go     # 内置工具工厂注册表
└── util/                   # 共享工具库
    ├── location.go         # IP-API 响应类型
    ├── weather.go          # wttr.in 响应类型与格式化
    └── chat/               # OpenAI SDK 适配层
        ├── bind.go         # Tool → OpenAI 工具定义绑定
        └── convert.go      # 领域类型与 OpenAI 类型的消息/响应转换
```

## 快速开始

### 前置要求

- Go 1.23+
- 一个 OpenAI 兼容的 API Key

### 安装与运行

1. **克隆仓库**

   ```bash
   git clone <repo-url> && cd manyoagent
   ```

2. **配置应用**

   创建 `config/config.yaml`：

   ```yaml
   Client:
     BaseURL: https://api.openai.com/v1
     APIKey: sk-your-api-key-here
     Model: gpt-4o
     Temperature: 0.7
     MaxResponseToken: 4000

   Agents:
     - Name: coder
       Description: "编写代码、读取文件、执行 shell 命令"
       DomainKey: coder
       Tools: [shell, read_file, write_file]

     - Name: planner
       Description: "规划复杂任务并将任务分派给工具或子智能体"
       DomainKey: planner
       Tools: [get_location, get_weather, coder]
   ```

3. **配置提示词**

   创建 `prompt/prompt.yaml`：

   ```yaml
   base:
     daily: 你是一个乐于助人的 AI 助手。

   domain:
     planner: 你是一个规划助手，要将复杂任务拆解为可执行的步骤。
     coder: 你是一个编码助手，可以使用工具创建、修改或运行文件。
   ```

4. **安装依赖并运行**

   ```bash
   go mod tidy
   go run main.go
   ```

## 配置说明

### 智能体配置（`config.yaml`）

| 字段 | 说明 |
|---|---|
| `Client.BaseURL` | OpenAI 兼容的 API 端点地址 |
| `Client.APIKey` | LLM 服务商的 API Key |
| `Client.Model` | 模型名称（如 `gpt-4o`、`deepseek-v4`） |
| `Client.Temperature` | 采样温度（0.0–2.0） |
| `Client.MaxResponseToken` | 最大响应 token 数 |
| `Agents[].Name` | 智能体唯一标识 |
| `Agents[].Description` | 智能体描述 |
| `Agents[].DomainKey` | 对应 `prompt.yaml` 中领域提示词的 key |
| `Agents[].Tools` | 工具名称列表（内置工具或其他智能体名称） |

### 内置工具

| 工具 | 说明 |
|---|---|
| `shell` | 执行 shell 命令并返回输出 |
| `read_file` | 按路径读取文件内容 |
| `write_file` | 将内容写入指定文件 |
| `get_weather` | 通过 wttr.in 查询城市天气 |
| `get_location` | 通过 IP 定位获取设备位置 |

### 自定义工具

实现 `tool.Tool` 接口：

```go
type Tool interface {
    Name() string
    Description() string
    Parameters() map[string]any
    Execute(ctx context.Context, args string) (string, error)
}
```

然后在 `tool/toolkit/registry.go` 中注册：

```go
var toolRegistry = map[string]func() tool.Tool{
    // ...已有工具
    "my_tool": func() tool.Tool { return &MyTool{} },
}
```

## 架构

```mermaid
graph TD
    Main[main.go] --> Config[config/]
    Main --> Prompt[prompt/]
    Main --> Client[client/]
    Main --> Factory[agent/Factory]
    Factory --> Agent[agent/Agent]
    Agent --> Memory[content/Memory]
    Agent --> ToolManager[toolkit/ToolManager]
    Agent --> LLMClient[client/LLMClient]
    ToolManager --> Tools[tool/Tool 实现]
    ToolManager --> SubAgents[智能体即工具]
    Main --> React[react/ReAct 循环]
    React --> Agent
```

### 核心设计模式

- **工厂模式** — `AgentFactory` 根据 YAML 配置构建智能体，自动装配工具和子智能体
- **智能体即工具** — 任何智能体可被其他智能体当作工具调用，支持层级组合
- **ReAct 循环** — `react` 包驱动「思考 → 行动 → 观察」循环，支持可配置的最大迭代次数
- **流式支持** — LLM 客户端和 ReAct 循环均通过回调 handler 支持实时流式输出

## 许可证

本项目基于 [MIT 许可证](LICENSE) 开源。
