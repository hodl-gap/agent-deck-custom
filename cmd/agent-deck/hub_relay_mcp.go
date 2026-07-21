package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/asheshgoplani/agent-deck/internal/logging"
)

const hubRelayMaxMessageBytes = 16 * 1024

const (
	hubRelayGroup = "GLaDOS"
	hubRelayTitle = "Command Center Hub"
)

type hubRelayRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type hubRelayResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *hubRelayError  `json:"error,omitempty"`
}

type hubRelayError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type hubRelaySession struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Group       string `json:"group"`
	Tool        string `json:"tool"`
	Status      string `json:"status"`
	TmuxSession string `json:"tmux_session"`
	Archived    bool   `json:"archived"`
}

type hubRelayServer struct {
	profile    string
	executable string
	hubID      string
	log        *slog.Logger
}

// handleHubRelayMCP runs the intentionally narrow stdio MCP boundary used by
// the Command Center Codex. It exposes no generic command execution or storage
// primitive: every target is revalidated against the live Agent Deck registry,
// and subprocess arguments are passed directly without a shell.
func handleHubRelayMCP(profile string) {
	executable, err := os.Executable()
	if err != nil {
		fmt.Fprintf(os.Stderr, "resolve agent-deck executable: %v\n", err)
		os.Exit(1)
	}
	server := &hubRelayServer{
		profile:    profile,
		executable: executable,
		hubID:      strings.TrimSpace(os.Getenv("AGENTDECK_INSTANCE_ID")),
		log:        logging.ForComponent(logging.CompWeb),
	}
	if err := server.serve(os.Stdin, os.Stdout); err != nil {
		server.log.Error("hub_relay_mcp_stopped", slog.String("error", err.Error()))
		fmt.Fprintf(os.Stderr, "hub relay MCP stopped: %v\n", err)
		os.Exit(1)
	}
}

func (s *hubRelayServer) serve(input io.Reader, output io.Writer) error {
	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 64*1024), 2*hubRelayMaxMessageBytes)
	encoder := json.NewEncoder(output)
	for scanner.Scan() {
		var request hubRelayRequest
		if err := json.Unmarshal(scanner.Bytes(), &request); err != nil {
			if encodeErr := encoder.Encode(hubRelayResponse{JSONRPC: "2.0", Error: &hubRelayError{Code: -32700, Message: "invalid JSON-RPC request"}}); encodeErr != nil {
				return fmt.Errorf("write parse error: %w", encodeErr)
			}
			continue
		}
		response, respond := s.dispatch(request)
		if !respond {
			continue
		}
		if err := encoder.Encode(response); err != nil {
			return fmt.Errorf("write MCP response: %w", err)
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("read MCP request: %w", err)
	}
	return nil
}

func (s *hubRelayServer) dispatch(request hubRelayRequest) (hubRelayResponse, bool) {
	response := hubRelayResponse{JSONRPC: "2.0", ID: request.ID}
	switch request.Method {
	case "initialize":
		response.Result = map[string]any{
			"protocolVersion": "2025-06-18",
			"capabilities":    map[string]any{"tools": map[string]any{"listChanged": false}},
			"serverInfo":      map[string]any{"name": "agent-deck-session-relay", "version": Version},
			"instructions":    "Relay only. List live sessions, read their latest output, and send the user's messages to an explicitly selected session. Never claim to have filesystem, shell, browser, or coding access.",
		}
	case "notifications/initialized", "notifications/cancelled":
		return hubRelayResponse{}, false
	case "ping":
		response.Result = map[string]any{}
	case "tools/list":
		response.Result = map[string]any{"tools": hubRelayTools()}
	case "tools/call":
		result, err := s.callTool(request.Params)
		if err != nil {
			s.log.Error("hub_relay_tool_failed", slog.String("error", err.Error()))
			response.Result = hubRelayToolResult(map[string]any{"error": err.Error()}, true)
		} else {
			response.Result = result
		}
	default:
		response.Error = &hubRelayError{Code: -32601, Message: "method not found"}
	}
	return response, true
}

func hubRelayTools() []map[string]any {
	return []map[string]any{
		{
			"name":        "list_sessions",
			"description": "List every currently open Agent Deck coding session, grouped by project. The Command Center hub itself is excluded.",
			"inputSchema": map[string]any{"type": "object", "properties": map[string]any{}, "additionalProperties": false},
			"annotations": map[string]any{"readOnlyHint": true, "openWorldHint": false},
		},
		{
			"name":        "read_session_output",
			"description": "Read the latest assistant response from one currently open session by its exact Agent Deck session id.",
			"inputSchema": map[string]any{
				"type": "object", "properties": map[string]any{"session_id": map[string]any{"type": "string"}},
				"required": []string{"session_id"}, "additionalProperties": false,
			},
			"annotations": map[string]any{"readOnlyHint": true, "openWorldHint": false},
		},
		{
			"name":        "send_message",
			"description": "Relay the user's message verbatim to one currently open Codex or Claude session by exact Agent Deck session id. Delivery is asynchronous.",
			"inputSchema": map[string]any{
				"type": "object", "properties": map[string]any{
					"session_id": map[string]any{"type": "string"},
					"message":    map[string]any{"type": "string", "minLength": 1, "maxLength": hubRelayMaxMessageBytes},
				},
				"required": []string{"session_id", "message"}, "additionalProperties": false,
			},
			"annotations": map[string]any{"readOnlyHint": false, "destructiveHint": false, "openWorldHint": false},
		},
	}
}

func (s *hubRelayServer) callTool(raw json.RawMessage) (map[string]any, error) {
	var call struct {
		Name      string         `json:"name"`
		Arguments map[string]any `json:"arguments"`
	}
	if err := json.Unmarshal(raw, &call); err != nil {
		return nil, fmt.Errorf("decode tool call: %w", err)
	}
	started := time.Now()
	var data any
	var err error
	switch call.Name {
	case "list_sessions":
		data, err = s.openSessions()
	case "read_session_output":
		data, err = s.readOutput(stringArgument(call.Arguments, "session_id"))
	case "send_message":
		message := stringArgument(call.Arguments, "message")
		if len(message) > hubRelayMaxMessageBytes {
			err = fmt.Errorf("message exceeds %d bytes", hubRelayMaxMessageBytes)
			break
		}
		data, err = s.sendMessage(stringArgument(call.Arguments, "session_id"), message)
	default:
		err = fmt.Errorf("unknown relay tool %q", call.Name)
	}
	hash := ""
	if message, ok := call.Arguments["message"].(string); ok {
		sum := sha256.Sum256([]byte(message))
		hash = hex.EncodeToString(sum[:])
	}
	s.log.Info("hub_relay_tool_call",
		slog.String("tool", call.Name),
		slog.String("target_session_id", stringArgument(call.Arguments, "session_id")),
		slog.String("message_sha256", hash),
		slog.Bool("success", err == nil),
		slog.Int64("duration_ms", time.Since(started).Milliseconds()))
	if err != nil {
		return nil, err
	}
	return hubRelayToolResult(data, false), nil
}

func stringArgument(arguments map[string]any, key string) string {
	value, _ := arguments[key].(string)
	return strings.TrimSpace(value)
}

func (s *hubRelayServer) openSessions() ([]hubRelaySession, error) {
	output, err := s.runCLI("list", "--json")
	if err != nil {
		return nil, err
	}
	var sessions []hubRelaySession
	if err := json.Unmarshal(output, &sessions); err != nil {
		return nil, fmt.Errorf("decode session registry: %w", err)
	}
	open := make([]hubRelaySession, 0, len(sessions))
	for _, item := range sessions {
		if item.Archived || item.ID == s.hubID || hubRelayIsHub(item) || item.TmuxSession == "" || !hubRelayOpenStatus(item.Status) {
			continue
		}
		open = append(open, item)
	}
	return open, nil
}

// hubRelayIsHub is an identity fallback for startup. Agent Deck injects
// AGENTDECK_INSTANCE_ID into tmux, but Codex can initialize MCP servers before
// that environment update is visible to its child process.
func hubRelayIsHub(session hubRelaySession) bool {
	return session.Group == hubRelayGroup && session.Title == hubRelayTitle
}

func hubRelayOpenStatus(status string) bool {
	switch status {
	case "running", "waiting", "idle":
		return true
	default:
		return false
	}
}

func (s *hubRelayServer) requireOpenSession(sessionID string) (hubRelaySession, error) {
	if sessionID == "" {
		return hubRelaySession{}, errors.New("session_id is required")
	}
	sessions, err := s.openSessions()
	if err != nil {
		return hubRelaySession{}, err
	}
	for _, item := range sessions {
		if item.ID == sessionID {
			return item, nil
		}
	}
	return hubRelaySession{}, fmt.Errorf("session %q is not currently open", sessionID)
}

func (s *hubRelayServer) readOutput(sessionID string) (any, error) {
	if _, err := s.requireOpenSession(sessionID); err != nil {
		return nil, err
	}
	output, err := s.runCLI("session", "output", sessionID, "--json")
	if err != nil {
		return nil, err
	}
	var decoded any
	if err := json.Unmarshal(output, &decoded); err != nil {
		return nil, fmt.Errorf("decode session output: %w", err)
	}
	return decoded, nil
}

func (s *hubRelayServer) sendMessage(sessionID, message string) (any, error) {
	if message == "" {
		return nil, errors.New("message is required")
	}
	if _, err := s.requireOpenSession(sessionID); err != nil {
		return nil, err
	}
	output, err := s.runCLI("session", "send", sessionID, message, "--no-wait", "--json")
	if err != nil {
		return nil, err
	}
	var decoded any
	if err := json.Unmarshal(output, &decoded); err != nil {
		return nil, fmt.Errorf("decode delivery result: %w", err)
	}
	return decoded, nil
}

func (s *hubRelayServer) runCLI(arguments ...string) ([]byte, error) {
	args := make([]string, 0, len(arguments)+2)
	if s.profile != "" {
		args = append(args, "-p", s.profile)
	}
	args = append(args, arguments...)
	command := exec.Command(s.executable, args...)
	command.Env = append(os.Environ(), "NO_COLOR=1", "AGENTDECK_COLOR=none")
	var stderr bytes.Buffer
	command.Stderr = &stderr
	output, err := command.Output()
	if err != nil {
		return nil, fmt.Errorf("agent-deck %s failed: %w: %s", strings.Join(arguments[:min(2, len(arguments))], " "), err, strings.TrimSpace(stderr.String()))
	}
	return output, nil
}

func hubRelayToolResult(data any, isError bool) map[string]any {
	encoded, err := json.Marshal(data)
	if err != nil {
		encoded = []byte(`{"error":"result serialization failed"}`)
		isError = true
	}
	return map[string]any{
		"content":           []map[string]any{{"type": "text", "text": string(encoded)}},
		"structuredContent": data,
		"isError":           isError,
	}
}
