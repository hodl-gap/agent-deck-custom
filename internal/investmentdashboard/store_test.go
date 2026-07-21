package investmentdashboard

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStoreMissingFileIsExplicitEmptyDocument(t *testing.T) {
	store, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	document, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if document.SchemaVersion != SchemaVersion || document.Investments == nil || len(document.Investments) != 0 {
		t.Fatalf("unexpected empty document: %+v", document)
	}
}

func TestStoreLoadsAndSortsStrictDocument(t *testing.T) {
	root := t.TempDir()
	store, err := NewStore(root)
	if err != nil {
		t.Fatal(err)
	}
	data := `{"schema_version":1,"investments":[
{"id":"old","investment":"Old","instrument":"A","thesis":"T","ingested_at":"2026-01-01T00:00:00Z","ingestion_price":{"amount":10,"currency":"USD"},"source":{"kind":"agent_deck_session","ref":"s1"}},
{"id":"new","investment":"New","instrument":"B","thesis":"T","ingested_at":"2026-02-01T00:00:00Z","ingestion_price":{"amount":20,"currency":"USD"},"current_quote":{"amount":21,"currency":"USD","as_of":"2026-02-02T00:00:00Z","provider":"test"},"source":{"kind":"agent_deck_session","ref":"s2"}}
]}`
	if err := os.WriteFile(filepath.Join(root, "current.json"), []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	document, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(document.Investments) != 2 || document.Investments[0].ID != "new" {
		t.Fatalf("unexpected order: %+v", document.Investments)
	}
}

func TestStoreHardFailsMalformedOrUnknownData(t *testing.T) {
	for name, data := range map[string]string{
		"unknown": `{"schema_version":1,"investments":[],"ignored":true}`,
		"invalid": `{"schema_version":1,"investments":[{"id":"x"}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			store, err := NewStore(root)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(store.Path(), []byte(data), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := store.Load(); err == nil || strings.TrimSpace(err.Error()) == "" {
				t.Fatal("expected explicit validation failure")
			}
		})
	}
}
