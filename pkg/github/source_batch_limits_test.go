package github

import (
	"context"
	"errors"
	"fmt"
	"testing"
)

func TestSourceBatchCancellation(t *testing.T) {
	b := []byte("abc")
	e := sourceBatchEntry{OID: fixtureOID(b, false), Mode: "100644", Size: len(b)}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	calls := 0
	out, err := buildSourceBatch(ctx, []string{"a"}, 3, map[string]sourceBatchEntry{"a": e}, func(context.Context, string) ([]byte, error) { calls++; return b, nil })
	if !errors.Is(err, context.Canceled) || out != nil || calls != 0 {
		t.Fatalf("cancelled request fetched data: %v %v %d", out, err, calls)
	}
}
func TestSourceBatchFileLimit(t *testing.T) {
	paths := make([]string, 33)
	tree := map[string]sourceBatchEntry{}
	for i := range paths {
		paths[i] = fmt.Sprintf("file-%d", i)
		tree[paths[i]] = sourceBatchEntry{OID: fixtureOID(nil, true), Mode: "100644", Size: 0}
	}
	calls := 0
	fetch := func(context.Context, string) ([]byte, error) { calls++; return nil, nil }
	out, err := buildSourceBatch(context.Background(), paths, 1, tree, fetch)
	if err == nil || out != nil || calls != 0 {
		t.Fatal("oversized batch accepted")
	}
	out, err = buildSourceBatch(context.Background(), paths[:32], 1, tree, fetch)
	if err != nil || len(out) != 32 || calls != 1 {
		t.Fatalf("boundary failed: %v %d %d", err, len(out), calls)
	}
}
