package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
)

// JSON-RPC 기본 구조체
type Request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      string          `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type Response struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      string      `json:"id"`
	Result  interface{} `json:"result,omitempty"`
	Error   interface{} `json:"error,omitempty"`
}

// "tool"의 정의
type Tool struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	InputSchema interface{} `json:"inputSchema"`
}

// MCP 서버가 제공할 Tool 목록
var tools = []Tool{
	{
		Name:        "echo",
		Description: "Echo back the given text",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"text": map[string]string{"type": "string"},
			},
			"required": []string{"text"},
		},
	},
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	for {
		line, err := reader.ReadBytes('\n')
		if err != nil {
			break
		}

		var req Request
		if err := json.Unmarshal(line, &req); err != nil {
			continue
		}

		switch req.Method {

		// MCP 스펙: 서버가 제공하는 툴을 반환
		case "tools.list":
			sendResponse(req.ID, map[string]interface{}{
				"tools": tools,
			})

		// MCP 스펙: 특정 툴 실행
		case "tools.invoke":
			var params struct {
				Name      string                 `json:"name"`
				Arguments map[string]interface{} `json:"arguments"`
			}
			json.Unmarshal(req.Params, &params)

			if params.Name == "echo" {
				text := params.Arguments["text"].(string)
				sendResponse(req.ID, map[string]interface{}{
					"output": text,
				})
			} else {
				sendError(req.ID, "unknown tool: "+params.Name)
			}

		default:
			sendError(req.ID, "unknown method: "+req.Method)
		}
	}
}

// JSON-RPC 응답 전송
func sendResponse(id string, result interface{}) {
	resp := Response{
		JSONRPC: "2.0",
		ID:      id,
		Result:  result,
	}
	b, _ := json.Marshal(resp)
	fmt.Println(string(b))
}

func sendError(id string, msg string) {
	resp := Response{
		JSONRPC: "2.0",
		ID:      id,
		Error: map[string]string{
			"message": msg,
		},
	}
	b, _ := json.Marshal(resp)
	fmt.Println(string(b))
}
