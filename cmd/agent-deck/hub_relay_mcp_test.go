package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHubRelayMCPExposesOnlyThreeRelayTools(t *testing.T) {
	server := &hubRelayServer{log: slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil))}
	request := hubRelayRequest{JSONRPC: "2.0", ID: json.RawMessage(`1`), Method: "tools/list"}
	response, respond := server.dispatch(request)
	if !respond || response.Error != nil {
		t.Fatalf("tools/list failed: respond=%v error=%v", respond, response.Error)
	}
	encoded, err := json.Marshal(response.Result)
	if err != nil {
		t.Fatal(err)
	}
	text := string(encoded)
	for _, name := range []string{"list_sessions", "read_session_output", "send_message"} {
		if !strings.Contains(text, `"name":"`+name+`"`) {
			t.Fatalf("missing relay tool %q: %s", name, text)
		}
	}
	for _, forbidden := range []string{"shell", "exec", "filesystem", "browser", "delete", "stop_session"} {
		if strings.Contains(text, `"name":"`+forbidden) {
			t.Fatalf("forbidden generic tool exposed: %s", text)
		}
	}
}

func TestHubRelayFiltersItselfAndRejectsClosedTargets(t *testing.T) {
	binDir := t.TempDir()
	fake := filepath.Join(binDir, "agent-deck")
	script := `#!/bin/sh
case "$*" in
  "list --json")
    printf '%s\n' '[{"id":"hub-id","title":"Command Center Hub","group":"GLaDOS","tool":"codex","status":"waiting","tmux_session":"hub-tmux","archived":false},{"id":"open-id","title":"worker","group":"project","tool":"claude","status":"waiting","tmux_session":"worker-tmux","archived":false},{"id":"closed-id","title":"closed","group":"project","tool":"codex","status":"stopped","tmux_session":"","archived":false}]'
    ;;
  *) exit 9 ;;
esac
`
	if err := os.WriteFile(fake, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	server := &hubRelayServer{
		executable: fake,
		log:        slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)),
	}
	sessions, err := server.openSessions()
	if err != nil {
		t.Fatalf("openSessions: %v", err)
	}
	if len(sessions) != 1 || sessions[0].ID != "open-id" {
		t.Fatalf("open sessions must exclude the identity-matched hub and closed records: %+v", sessions)
	}
	if _, err := server.requireOpenSession("closed-id"); err == nil {
		t.Fatal("closed target must fail explicitly")
	}
}

func TestHubRelayStdioInitializeAndNotificationContract(t *testing.T) {
	server := &hubRelayServer{log: slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil))}
	input := strings.NewReader("{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"initialize\",\"params\":{}}\n" +
		"{\"jsonrpc\":\"2.0\",\"method\":\"notifications/initialized\"}\n")
	var output bytes.Buffer
	if err := server.serve(input, &output); err != nil {
		t.Fatalf("serve: %v", err)
	}
	scanner := bufio.NewScanner(&output)
	if !scanner.Scan() {
		t.Fatal("missing initialize response")
	}
	var response hubRelayResponse
	if err := json.Unmarshal(scanner.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response.Error != nil || response.Result == nil {
		t.Fatalf("invalid initialize response: %+v", response)
	}
	if scanner.Scan() {
		t.Fatalf("notifications must not receive a response: %s", scanner.Text())
	}
}
