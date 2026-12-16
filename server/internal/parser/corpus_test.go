package parser

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)





type corpusCase struct {
	Name     string `json:"name"`
	Provider string `json:"provider"`
	SenderID string `json:"sender_id"`
	Source   string `json:"source"`
	Body     string `json:"body"`
	Received string `json:"received_at"`
	Expect   *struct {
		TrxID           string `json:"trx_id"`
		AmountPaisa     int64  `json:"amount_paisa"`
		SenderNumber    string `json:"sender_number"`
		Reference       string `json:"reference"`
		TimestampSource string `json:"timestamp_source"`
	} `json:"expect"`
	ExpectError string `json:"expect_error"`
}

type corpusFile struct {
	Cases []corpusCase `json:"cases"`
}




var errorByName = map[string]error{
	"ErrUnrecognized":    ErrUnrecognized,
	"ErrNotReceived":     ErrNotReceived,
	"ErrSensitive":       ErrSensitive,
	"ErrUnknownProvider": ErrUnknownProvider,
}

func loadCorpus(t *testing.T) corpusFile {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "corpus", "cases.json"))
	if err != nil {
		t.Fatalf("read corpus: %v", err)
	}
	var file corpusFile
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatalf("parse corpus: %v", err)
	}
	if len(file.Cases) == 0 {
		t.Fatal("the corpus is empty")
	}
	return file
}

func TestCorpus(t *testing.T) {
	file := loadCorpus(t)
	for _, testCase := range file.Cases {
		testCase := testCase
		t.Run(testCase.Name, func(t *testing.T) {
			if testCase.Provider == "" || testCase.Body == "" {
				t.Fatal("a case needs a provider and a body")
			}
			receivedAt, err := time.Parse(time.RFC3339, testCase.Received)
			if err != nil {
				t.Fatalf("received_at must be RFC3339: %v", err)
			}
			result, err := Parse(testCase.Provider, testCase.Body, receivedAt)

			if testCase.ExpectError != "" {
				want, known := errorByName[testCase.ExpectError]
				if !known {
					t.Fatalf("expect_error %q is not a parser sentinel", testCase.ExpectError)
				}
				if !errors.Is(err, want) {
					t.Fatalf("want %s, got %v (result %#v)", testCase.ExpectError, err, result)
				}
				if testCase.Expect != nil {
					t.Fatal("a case either parses or refuses, not both")
				}
				return
			}

			if err != nil {
				t.Fatalf("expected a parse, got %v", err)
			}
			expect := testCase.Expect
			if expect == nil {
				t.Fatal("a parsing case needs an expect block")
			}
			if result.TrxID != expect.TrxID {
				t.Errorf("trx_id = %q, want %q", result.TrxID, expect.TrxID)
			}
			if result.AmountPaisa != expect.AmountPaisa {
				t.Errorf("amount_paisa = %d, want %d", result.AmountPaisa, expect.AmountPaisa)
			}
			if expect.SenderNumber != "" && result.SenderNumber != expect.SenderNumber {
				t.Errorf("sender_number = %q, want %q", result.SenderNumber, expect.SenderNumber)
			}
			if expect.Reference != "" && result.Reference != expect.Reference {
				t.Errorf("reference = %q, want %q", result.Reference, expect.Reference)
			}
			if expect.TimestampSource != "" && result.TimestampSource != expect.TimestampSource {
				t.Errorf("timestamp_source = %q, want %q", result.TimestampSource, expect.TimestampSource)
			}
		})
	}
}

func TestCorpusCoversEveryProvider(t *testing.T) {
	file := loadCorpus(t)
	seen := map[string]int{}
	for _, testCase := range file.Cases {
		seen[testCase.Provider]++
	}
	for _, provider := range SupportedProviders() {
		if seen[provider] == 0 {
			t.Errorf("no corpus case covers %s", provider)
		}
	}
}






func TestCorpusDoesNotClaimConfirmation(t *testing.T) {
	file := loadCorpus(t)
	real := map[string]int{}
	for _, testCase := range file.Cases {
		if testCase.Source == "real" {
			real[testCase.Provider]++
		}
	}
	for _, provider := range SupportedProviders() {
		if real[provider] == 0 {
			t.Logf("%s has no real anonymised message yet; the provider catalog must stay unconfirmed", provider)
		}
	}
	
	for _, testCase := range file.Cases {
		if testCase.Source != "fake" && testCase.Source != "real" {
			t.Errorf("case %q has source %q, want fake or real", testCase.Name, testCase.Source)
		}
	}
	if len(real) > 0 && os.Getenv("SWIPPAY_CORPUS_REAL") == "" {
		t.Log(fmt.Sprintf("corpus now holds %v real message(s); update provider_catalog.confirmed when they are signed off", real))
	}
}
