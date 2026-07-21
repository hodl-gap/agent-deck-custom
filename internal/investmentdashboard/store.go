// Package investmentdashboard owns the strict local read model rendered by
// Agent Deck's investment Dashboard. Semantic thesis generation and market
// quote collection are intentionally outside this package.
package investmentdashboard

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/asheshgoplani/agent-deck/internal/agentpaths"
)

const SchemaVersion = 1

type Price struct {
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"`
}

type Quote struct {
	Price
	AsOf     time.Time `json:"as_of"`
	Provider string    `json:"provider"`
}

type Source struct {
	Kind string `json:"kind"`
	Ref  string `json:"ref"`
}

type Investment struct {
	ID             string    `json:"id"`
	Investment     string    `json:"investment"`
	Instrument     string    `json:"instrument"`
	Thesis         string    `json:"thesis"`
	IngestedAt     time.Time `json:"ingested_at"`
	IngestionPrice Price     `json:"ingestion_price"`
	CurrentQuote   *Quote    `json:"current_quote,omitempty"`
	Source         Source    `json:"source"`
}

type Document struct {
	SchemaVersion int          `json:"schema_version"`
	Investments   []Investment `json:"investments"`
}

type Store struct{ path string }

func NewStore(root string) (*Store, error) {
	root = strings.TrimSpace(root)
	if root == "" {
		dataDir, err := agentpaths.DataDir()
		if err != nil {
			return nil, fmt.Errorf("resolve investment dashboard data dir: %w", err)
		}
		root = filepath.Join(dataDir, "investment-dashboard")
	}
	if !filepath.IsAbs(root) {
		return nil, fmt.Errorf("investment dashboard root must be absolute: %q", root)
	}
	if err := os.MkdirAll(root, 0o700); err != nil {
		return nil, fmt.Errorf("create investment dashboard root: %w", err)
	}
	return &Store{path: filepath.Join(root, "current.json")}, nil
}

func (s *Store) Path() string { return s.path }

func (s *Store) Load() (Document, error) {
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return Document{SchemaVersion: SchemaVersion, Investments: []Investment{}}, nil
	}
	if err != nil {
		return Document{}, fmt.Errorf("read investment dashboard: %w", err)
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var document Document
	if err := decoder.Decode(&document); err != nil {
		return Document{}, fmt.Errorf("decode investment dashboard: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return Document{}, errors.New("decode investment dashboard: multiple JSON values")
		}
		return Document{}, fmt.Errorf("decode investment dashboard trailing data: %w", err)
	}
	if err := validateDocument(document); err != nil {
		return Document{}, err
	}
	sort.SliceStable(document.Investments, func(i, j int) bool {
		return document.Investments[i].IngestedAt.After(document.Investments[j].IngestedAt)
	})
	return document, nil
}

func validateDocument(document Document) error {
	if document.SchemaVersion != SchemaVersion {
		return fmt.Errorf("unsupported investment dashboard schema_version=%d", document.SchemaVersion)
	}
	if document.Investments == nil {
		return errors.New("investment dashboard investments must be an array")
	}
	seen := make(map[string]struct{}, len(document.Investments))
	for i, item := range document.Investments {
		prefix := fmt.Sprintf("investments[%d]", i)
		for field, value := range map[string]string{
			"id": item.ID, "investment": item.Investment, "instrument": item.Instrument,
			"thesis": item.Thesis, "source.kind": item.Source.Kind, "source.ref": item.Source.Ref,
		} {
			if strings.TrimSpace(value) == "" {
				return fmt.Errorf("%s.%s is required", prefix, field)
			}
		}
		if len(item.Thesis) > 16*1024 {
			return fmt.Errorf("%s.thesis exceeds 16384 bytes", prefix)
		}
		if item.IngestedAt.IsZero() {
			return fmt.Errorf("%s.ingested_at is required", prefix)
		}
		if err := validatePrice(prefix+".ingestion_price", item.IngestionPrice); err != nil {
			return err
		}
		if item.CurrentQuote != nil {
			if err := validatePrice(prefix+".current_quote", item.CurrentQuote.Price); err != nil {
				return err
			}
			if item.CurrentQuote.AsOf.IsZero() || strings.TrimSpace(item.CurrentQuote.Provider) == "" {
				return fmt.Errorf("%s.current_quote requires as_of and provider", prefix)
			}
		}
		if _, exists := seen[item.ID]; exists {
			return fmt.Errorf("duplicate investment id %q", item.ID)
		}
		seen[item.ID] = struct{}{}
	}
	return nil
}

func validatePrice(field string, price Price) error {
	if math.IsNaN(price.Amount) || math.IsInf(price.Amount, 0) || price.Amount <= 0 {
		return fmt.Errorf("%s.amount must be a finite positive number", field)
	}
	if strings.TrimSpace(price.Currency) == "" {
		return fmt.Errorf("%s.currency is required", field)
	}
	return nil
}
