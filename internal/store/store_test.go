package store_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/NethermindEth/starknet-golden-tests/internal/rpc"
	"github.com/NethermindEth/starknet-golden-tests/internal/store"
)

func TestWriteReadFile(t *testing.T) {
	header := store.Header{ChainID: "0x1", SpecVersion: "0.10.3", CorpusDigest: "d"}
	records := []store.Record{
		{Key: "b", Method: "m", Response: rpc.Response{Result: json.RawMessage(`{"x":1}`)}},
		{Key: "a", Method: "m", Response: rpc.Response{Error: json.RawMessage(`{"code":24,"message":"Block not found"}`)}},
	}
	for _, name := range []string{"r.jsonl", "r.jsonl.zst"} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "sub", name)
			require.NoError(t, store.WriteFile(path, header, records))
			got, err := store.ReadFile(path)
			require.NoError(t, err)
			assert.Equal(t, header, got.Header)
			assert.Equal(t, map[string]store.Record{"a": records[1], "b": records[0]}, got.ByKey)

			first, err := os.ReadFile(path)
			require.NoError(t, err)
			require.NoError(t, store.WriteFile(path, header, records))
			second, err := os.ReadFile(path)
			require.NoError(t, err)
			assert.Equal(t, first, second, "the same records give the same bytes")
		})
	}
}

func TestWriteFileFailureKeepsTheFile(t *testing.T) {
	header := store.Header{ChainID: "0x1", SpecVersion: "0.10.3"}
	good := []store.Record{{Key: "a", Method: "m", Response: rpc.Response{Result: json.RawMessage(`1`)}}}
	// Invalid raw JSON makes the encoder fail after the header line.
	bad := []store.Record{{Key: "a", Method: "m", Response: rpc.Response{Result: json.RawMessage(`{`)}}}
	for _, name := range []string{"r.jsonl", "r.jsonl.zst"} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, name)
			require.NoError(t, store.WriteFile(path, header, good))
			before, err := os.ReadFile(path)
			require.NoError(t, err)

			require.Error(t, store.WriteFile(path, header, bad))
			after, err := os.ReadFile(path)
			require.NoError(t, err)
			assert.Equal(t, before, after, "a failed write leaves the file as it was")
			entries, err := os.ReadDir(dir)
			require.NoError(t, err)
			assert.Len(t, entries, 1, "no temporary file is left")
		})
	}
}
