package github

import (
	"context"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"testing"
)

func fixtureOID(b []byte, wide bool) string {
	framed := append([]byte(fmt.Sprintf("blob %d\x00", len(b))), b...)
	if wide {
		h := sha256.Sum256(framed)
		return hex.EncodeToString(h[:])
	}
	h := sha1.Sum(framed)
	return hex.EncodeToString(h[:])
}
func TestBatchCore(t *testing.T) {
	a, b := []byte("one"), []byte{0, 255, 10}
	tree := map[string]sourceBatchEntry{"a": {OID: fixtureOID(a, false), Mode: "100644", Size: len(a)}, "dir/b": {OID: fixtureOID(b, true), Mode: "100755", Size: len(b)}}
	calls := 0
	fetch := func(_ context.Context, oid string) ([]byte, error) {
		calls++
		if oid == tree["a"].OID {
			return a, nil
		}
		return b, nil
	}
	out, err := buildSourceBatch(context.Background(), []string{"a", "dir/b"}, 6, tree, fetch)
	if err != nil || len(out) != 2 || out[1].Data != "AP8K" || out[1].Mode != "100755" || calls != 2 {
		t.Fatalf("out=%+v calls=%d err=%v", out, calls, err)
	}
}
func TestBatchRejects(t *testing.T) {
	b := []byte("abc")
	tree := map[string]sourceBatchEntry{"a": {OID: fixtureOID(b, false), Mode: "100644", Size: 3}, "link": {OID: fixtureOID(b, false), Mode: "120000", Size: 3}}
	for _, tc := range []struct {
		name  string
		paths []string
		limit int
	}{{"duplicate", []string{"a", "a"}, 10}, {"missing", []string{"missing"}, 10}, {"unsafe", []string{"../a"}, 10}, {"symlink", []string{"link"}, 10}, {"budget", []string{"a"}, 2}, {"empty", nil, 10}, {"badlimit", []string{"a"}, 42001}} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			out, err := buildSourceBatch(context.Background(), tc.paths, tc.limit, tree, func(context.Context, string) ([]byte, error) { calls++; return b, nil })
			if err == nil || out != nil || calls != 0 {
				t.Fatalf("accepted or fetched: %v %d %v", out, calls, err)
			}
		})
	}
}
func TestBatchIntegrityAndDedup(t *testing.T) {
	b := []byte("abc")
	e := sourceBatchEntry{OID: fixtureOID(b, true), Mode: "100644", Size: 3}
	tree := map[string]sourceBatchEntry{"a": e, "b": e}
	calls := 0
	out, err := buildSourceBatch(context.Background(), []string{"a", "b"}, 6, tree, func(context.Context, string) ([]byte, error) { calls++; return b, nil })
	if err != nil || len(out) != 2 || calls != 1 {
		t.Fatalf("dedup failed %v %d %v", out, calls, err)
	}
	out, err = buildSourceBatch(context.Background(), []string{"a"}, 3, tree, func(context.Context, string) ([]byte, error) { return []byte("bad"), nil })
	if err == nil || out != nil {
		t.Fatal("tampered content accepted")
	}
}
