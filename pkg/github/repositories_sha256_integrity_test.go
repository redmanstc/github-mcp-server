package github

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
)

func TestOA05CBlobIntegrity(t *testing.T) {
	content := []byte{}
	for _, oid := range []string{"e69de29bb2d1d6434b8b29ae775ad8c2e48c5391", "473a0f4c3be8a93681a267e3b1e9a7dcda1185436fe141f7749120a303721813"} {
		if !matchesGitBlobOID(content, oid) || !matchesGitBlobOID(content, strings.ToUpper(oid)) {
			t.Fatalf("valid Git blob rejected: %s", oid)
		}
		if matchesGitBlobOID([]byte("changed"), oid) {
			t.Fatalf("modified blob accepted: %s", oid)
		}
	}
	raw := sha256.Sum256(content)
	if matchesGitBlobOID(content, hex.EncodeToString(raw[:])) {
		t.Fatal("raw file digest accepted as Git blob ID")
	}
}
