package github

import (
	"context"
	"crypto/sha1" //nolint:gosec // Legacy Git object identity.
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"
)

const sourceBatchMaxBytes = 42000
const sourceBatchMaxFiles = 32

type sourceBatchEntry struct {
	OID, Mode string
	Size      int
}
type SourceBatchRow struct {
	Path   string `json:"path"`
	OID    string `json:"oid"`
	Mode   string `json:"mode"`
	Size   int    `json:"size"`
	SHA256 string `json:"sha256"`
	Data   string `json:"data"`
}

func sourceBatchOIDValid(oid string) bool {
	if len(oid) != 40 && len(oid) != 64 {
		return false
	}
	_, err := hex.DecodeString(oid)
	return err == nil && oid == strings.ToLower(oid)
}
func sourceBatchPathValid(p string) bool {
	if p == "" || len(p) > 1024 || strings.ContainsAny(p, "\\\x00\r\n") {
		return false
	}
	for _, part := range strings.Split(p, "/") {
		if part == "" || part == "." || part == ".." || strings.EqualFold(part, ".git") {
			return false
		}
	}
	return true
}
func validateSourceBatch(paths []string, limit int) error {
	if len(paths) == 0 || len(paths) > sourceBatchMaxFiles || limit <= 0 || limit > sourceBatchMaxBytes {
		return fmt.Errorf("invalid batch limits")
	}
	seen := map[string]bool{}
	for _, p := range paths {
		if !sourceBatchPathValid(p) || seen[p] {
			return fmt.Errorf("invalid or duplicate path")
		}
		seen[p] = true
	}
	return nil
}
func sourceBatchOIDMatches(b []byte, oid string) bool {
	if !sourceBatchOIDValid(oid) {
		return false
	}
	framed := append([]byte(fmt.Sprintf("blob %d\x00", len(b))), b...)
	if len(oid) == 40 {
		h := sha1.Sum(framed)
		return hex.EncodeToString(h[:]) == oid
	} //nolint:gosec // Legacy Git object identity.
	h := sha256.Sum256(framed)
	return hex.EncodeToString(h[:]) == oid
}
func buildSourceBatch(ctx context.Context, paths []string, limit int, tree map[string]sourceBatchEntry, fetch func(context.Context, string) ([]byte, error)) ([]SourceBatchRow, error) {
	if err := validateSourceBatch(paths, limit); err != nil {
		return nil, err
	}
	total := 0
	for _, p := range paths {
		e, ok := tree[p]
		if !ok || (e.Mode != "100644" && e.Mode != "100755") || !sourceBatchOIDValid(e.OID) || e.Size < 0 {
			return nil, fmt.Errorf("missing or unsupported path %q", p)
		}
		if e.Size > limit-total {
			return nil, fmt.Errorf("batch byte budget exceeded")
		}
		total += e.Size
	}
	out := make([]SourceBatchRow, 0, len(paths))
	seen := map[string][]byte{}
	for _, p := range paths {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		e := tree[p]
		b, ok := seen[e.OID]
		if !ok {
			var err error
			b, err = fetch(ctx, e.OID)
			if err != nil {
				return nil, fmt.Errorf("fetch %q: %w", p, err)
			}
			seen[e.OID] = b
		}
		if len(b) != e.Size || !sourceBatchOIDMatches(b, e.OID) {
			return nil, fmt.Errorf("blob integrity mismatch for %q", p)
		}
		h := sha256.Sum256(b)
		out = append(out, SourceBatchRow{Path: p, OID: e.OID, Mode: e.Mode, Size: e.Size, SHA256: hex.EncodeToString(h[:]), Data: base64.StdEncoding.EncodeToString(b)})
	}
	return out, nil
}
