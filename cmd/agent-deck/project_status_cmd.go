package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/asheshgoplani/agent-deck/internal/projectstatus"
	"github.com/asheshgoplani/agent-deck/internal/session"
)

func projectStatusGroup(arg string) (string, error) {
	if group := strings.TrimSpace(arg); group != "" {
		return group, nil
	}
	if group := strings.TrimSpace(os.Getenv("AGENTDECK_GROUP")); group != "" {
		return group, nil
	}
	return "", errors.New("group is required (pass it explicitly or run inside a managed session with AGENTDECK_GROUP)")
}

func projectStatusStore() *projectstatus.Store {
	store, err := projectstatus.NewStore("")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: initialize project-status store: %v\n", err)
		os.Exit(1)
	}
	return store
}

func writeProjectStatusJSON(value any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(value); err != nil {
		fmt.Fprintf(os.Stderr, "Error: encode project-status response: %v\n", err)
		os.Exit(1)
	}
}

func handleProjectStatus(args []string) {
	if len(args) == 0 {
		printProjectStatusHelp()
		return
	}
	switch args[0] {
	case "read", "show":
		handleProjectStatusRead(args[1:])
	case "commit", "report":
		handleProjectStatusCommit(args[1:])
	case "set-goal":
		handleProjectStatusSetGoal(args[1:])
	case "history":
		handleProjectStatusHistory(args[1:])
	case "template":
		writeProjectStatusJSON(struct {
			CurrentStatus    string                         `json:"current_status"`
			SessionSummary   string                         `json:"session_summary"`
			Completed        []projectstatus.CompletedInput `json:"completed"`
			PendingUpserts   []projectstatus.PendingInput   `json:"pending_upserts"`
			PendingRemoveIDs []string                       `json:"pending_remove_ids"`
			BlockerUpserts   []projectstatus.BlockerInput   `json:"blocker_upserts"`
			BlockerRemoveIDs []string                       `json:"blocker_remove_ids"`
		}{
			CurrentStatus:    "Brief, evidence-based status across the project",
			SessionSummary:   "What this session changed or learned",
			Completed:        []projectstatus.CompletedInput{},
			PendingUpserts:   []projectstatus.PendingInput{},
			PendingRemoveIDs: []string{},
			BlockerUpserts:   []projectstatus.BlockerInput{},
			BlockerRemoveIDs: []string{},
		})
	case "install-monitor":
		path, err := session.InstallTransitionNotifierDaemon()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: install project-status lifecycle monitor: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Project-status lifecycle monitor installed: %s\n", path)
	case "help", "--help", "-h":
		printProjectStatusHelp()
	default:
		fmt.Fprintf(os.Stderr, "Error: unknown project-status command %q\n", args[0])
		printProjectStatusHelp()
		os.Exit(1)
	}
}

func printProjectStatusHelp() {
	fmt.Println("Usage: agent-deck project-status <command> [group] [options]")
	fmt.Println()
	fmt.Println("Agent-maintained, versioned status ledger for Agent Deck groups.")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  read [group]                         Read the goal, current state, and version")
	fmt.Println("  commit [group] --base-version N --input FILE|-")
	fmt.Println("                                       Apply an agent-authored semantic patch")
	fmt.Println("  set-goal <group> --goal TEXT         Explicitly set the user-owned goal")
	fmt.Println("  history [group]                      Read the append-only audit history")
	fmt.Println("  template                             Print the strict agent patch schema")
	fmt.Println("  install-monitor                      Install the persistent lifecycle monitor")
	fmt.Println()
	fmt.Println("Inside a managed session, group and session identity default from")
	fmt.Println("AGENTDECK_GROUP and AGENTDECK_INSTANCE_ID.")
}

func handleProjectStatusRead(args []string) {
	fs := flag.NewFlagSet("project-status read", flag.ExitOnError)
	_ = fs.Bool("json", true, "Output JSON (always enabled)")
	if err := fs.Parse(normalizeArgs(fs, args)); err != nil {
		os.Exit(1)
	}
	group, err := projectStatusGroup(fs.Arg(0))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	state, err := projectStatusStore().Load(group)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: read project status: %v\n", err)
		os.Exit(1)
	}
	writeProjectStatusJSON(state)
}

func patchReader(path string) (io.Reader, func(), error) {
	path = strings.TrimSpace(path)
	if path == "-" {
		return os.Stdin, func() {}, nil
	}
	if path == "" {
		return nil, nil, errors.New("--input FILE|- is required")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, fmt.Errorf("open patch input: %w", err)
	}
	return f, func() { _ = f.Close() }, nil
}

func handleProjectStatusCommit(args []string) {
	fs := flag.NewFlagSet("project-status commit", flag.ExitOnError)
	baseVersion := fs.Uint64("base-version", 0, "Version returned by the preceding read")
	input := fs.String("input", "", "Patch JSON file, or - for stdin")
	sessionID := fs.String("session-id", "", "Agent Deck session ID (defaults to AGENTDECK_INSTANCE_ID)")
	tool := fs.String("tool", "", "Agent tool (defaults to AGENTDECK_TOOL)")
	if err := fs.Parse(normalizeArgs(fs, args)); err != nil {
		os.Exit(1)
	}
	group, err := projectStatusGroup(fs.Arg(0))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	identity := strings.TrimSpace(*sessionID)
	if identity == "" {
		identity = strings.TrimSpace(os.Getenv("AGENTDECK_INSTANCE_ID"))
	}
	if identity == "" {
		fmt.Fprintln(os.Stderr, "Error: session identity is required (use --session-id or run inside Agent Deck)")
		os.Exit(1)
	}
	resolvedTool := strings.TrimSpace(*tool)
	if resolvedTool == "" {
		resolvedTool = strings.TrimSpace(os.Getenv("AGENTDECK_TOOL"))
	}
	r, closeFn, err := patchReader(*input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	defer closeFn()
	patch, err := projectstatus.DecodePatch(r)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	state, err := projectStatusStore().Commit(projectstatus.CommitRequest{Group: group, BaseVersion: *baseVersion, SessionID: identity, Tool: resolvedTool, Patch: patch})
	if err != nil {
		if errors.Is(err, projectstatus.ErrVersionConflict) {
			fmt.Fprintf(os.Stderr, "Conflict: %v\n", err)
			os.Exit(3)
		}
		fmt.Fprintf(os.Stderr, "Error: commit project status: %v\n", err)
		os.Exit(1)
	}
	writeProjectStatusJSON(state)
}

func handleProjectStatusSetGoal(args []string) {
	fs := flag.NewFlagSet("project-status set-goal", flag.ExitOnError)
	goal := fs.String("goal", "", "User-approved project goal")
	actor := fs.String("actor", "user", "Audit actor label")
	userAuthorized := fs.Bool("user-authorized", false, "Confirm an explicit user request when invoked inside a managed agent session")
	if err := fs.Parse(normalizeArgs(fs, args)); err != nil {
		os.Exit(1)
	}
	group, err := projectStatusGroup(fs.Arg(0))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	if strings.TrimSpace(os.Getenv("AGENTDECK_INSTANCE_ID")) != "" && !*userAuthorized {
		fmt.Fprintln(os.Stderr, "Error: set-goal is user-owned; inside a managed agent session it requires --user-authorized after an explicit user request")
		os.Exit(1)
	}
	state, err := projectStatusStore().SetGoal(group, *goal, *actor)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: set project goal: %v\n", err)
		os.Exit(1)
	}
	writeProjectStatusJSON(state)
}

func handleProjectStatusHistory(args []string) {
	fs := flag.NewFlagSet("project-status history", flag.ExitOnError)
	_ = fs.Bool("json", true, "Output JSON (always enabled)")
	if err := fs.Parse(normalizeArgs(fs, args)); err != nil {
		os.Exit(1)
	}
	group, err := projectStatusGroup(fs.Arg(0))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	events, err := projectStatusStore().History(group)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: read project-status history: %v\n", err)
		os.Exit(1)
	}
	writeProjectStatusJSON(events)
}
