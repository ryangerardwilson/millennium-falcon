package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/ryangerardwilson/millennium-falcon/internal/version"
	"github.com/ryangerardwilson/millennium-falcon/internal/bots/l337/memory"
)

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Serve runs the stdio JSON-RPC 2.0 MCP server until EOF.
func Serve(ctx context.Context, eng *memory.Engine, in io.Reader, out io.Writer) error {
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	enc := json.NewEncoder(out)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var req rpcRequest
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			_ = enc.Encode(rpcResponse{
				JSONRPC: "2.0",
				Error:   &rpcError{Code: -32700, Message: "parse error"},
			})
			continue
		}
		if len(req.ID) == 0 || string(req.ID) == "null" {
			continue // notification
		}
		resp := dispatch(ctx, eng, req)
		if err := enc.Encode(resp); err != nil {
			return err
		}
	}
	return scanner.Err()
}

func dispatch(ctx context.Context, eng *memory.Engine, req rpcRequest) rpcResponse {
	resp := rpcResponse{JSONRPC: "2.0", ID: req.ID}
	switch req.Method {
	case "initialize":
		resp.Result = map[string]any{
			"protocolVersion": "2024-11-05",
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": "l337", "version": version.Version},
		}
	case "ping":
		resp.Result = map[string]any{}
	case "tools/list":
		resp.Result = map[string]any{"tools": toolSchemas()}
	case "tools/call":
		res, err := callTool(ctx, eng, req.Params)
		if err != nil {
			resp.Result = map[string]any{
				"isError": true,
				"content": []map[string]any{{"type": "text", "text": err.Error()}},
			}
		} else {
			resp.Result = map[string]any{
				"content": []map[string]any{{"type": "text", "text": res}},
			}
		}
	default:
		resp.Error = &rpcError{Code: -32601, Message: fmt.Sprintf("method not found: %s", req.Method)}
	}
	return resp
}

func toolSchemas() []map[string]any {
	return []map[string]any{
		{
			"name":        "memory_search",
			"description": "Search l337 shared cross-agent memory across global and workspace scopes.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query": map[string]any{"type": "string", "description": "Search query"},
					"scope": map[string]any{"type": "string", "description": "all, global, or workspace"},
					"limit": map[string]any{"type": "integer", "description": "Max results (default 10)"},
				},
				"required": []string{"query"},
			},
		},
		{
			"name":        "memory_get",
			"description": "Read a specific l337 memory Markdown file by its key (e.g. global/topics/habits.md).",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"key": map[string]any{"type": "string", "description": "Memory key path"},
				},
				"required": []string{"key"},
			},
		},
		{
			"name":        "memory_remember",
			"description": "Record a durable habit, decision, or project fact into l337 memory.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"text":  map[string]any{"type": "string", "description": "Durable note to remember"},
					"scope": map[string]any{"type": "string", "description": "global or workspace (default global)"},
					"cwd":   map[string]any{"type": "string", "description": "Working directory for workspace scope resolution"},
				},
				"required": []string{"text"},
			},
		},
		{
			"name":        "memory_forget",
			"description": "Remove a memory entry by exact key or search query.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"target": map[string]any{"type": "string", "description": "Exact key or search query to forget"},
					"scope":  map[string]any{"type": "string", "description": "Optional scope filter"},
				},
				"required": []string{"target"},
			},
		},
	}
}

func callTool(ctx context.Context, eng *memory.Engine, rawParams json.RawMessage) (string, error) {
	var params struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := json.Unmarshal(rawParams, &params); err != nil {
		return "", err
	}
	switch params.Name {
	case "memory_search":
		var args struct {
			Query string `json:"query"`
			Scope string `json:"scope"`
			Limit int    `json:"limit"`
		}
		if err := json.Unmarshal(params.Arguments, &args); err != nil {
			return "", err
		}
		scope := resolveRequestedScope(eng, args.Scope, "")
		hits, err := eng.Search(args.Query, scope, args.Limit)
		if err != nil {
			return "", err
		}
		out, _ := json.MarshalIndent(hits, "", "  ")
		return string(out), nil
	case "memory_get":
		var args struct {
			Key string `json:"key"`
		}
		if err := json.Unmarshal(params.Arguments, &args); err != nil {
			return "", err
		}
		return eng.ReadFile(args.Key)
	case "memory_remember":
		var args struct {
			Text  string `json:"text"`
			Scope string `json:"scope"`
			Cwd   string `json:"cwd"`
		}
		if err := json.Unmarshal(params.Arguments, &args); err != nil {
			return "", err
		}
		scope := resolveRequestedScope(eng, args.Scope, args.Cwd)
		if scope == "" || scope == "all" {
			scope = memory.GlobalScope
		}
		key, err := eng.Remember(ctx, scope, "mcp", args.Text)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("saved %s", key), nil
	case "memory_forget":
		var args struct {
			Target string `json:"target"`
			Scope  string `json:"scope"`
		}
		if err := json.Unmarshal(params.Arguments, &args); err != nil {
			return "", err
		}
		removed, err := eng.Forget(ctx, args.Target, resolveRequestedScope(eng, args.Scope, ""))
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("removed %d entries: %s", len(removed), strings.Join(removed, ", ")), nil
	default:
		return "", fmt.Errorf("unknown tool: %s", params.Name)
	}
}

func resolveRequestedScope(eng *memory.Engine, scope, cwd string) string {
	s := strings.TrimSpace(scope)
	if s == "" || s == "all" || s == memory.GlobalScope {
		return s
	}
	if s == "workspace" {
		if cwd == "" {
			cwd, _ = os.Getwd()
		}
		if ws := eng.WorkspaceScopeForDir(cwd); ws != "" {
			return ws
		}
		return memory.GlobalScope
	}
	return s
}
