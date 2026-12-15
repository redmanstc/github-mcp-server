package github

import (
    "context"
    "encoding/base64"
    "strings"
    "testing"

    "github.com/google/go-github/v92/github"
)

func TestOA05CGitSHA256ObjectID(t *testing.T) {
    for _, oid := range []string{strings.Repeat("a", 40), strings.Repeat("b", 64)} {
        if !looksLikeSHA(oid) { t.Fatalf("valid Git OID rejected: %s", oid) }
    }
    for _, oid := range []string{"", strings.Repeat("a", 63), strings.Repeat("z", 64)} {
        if looksLikeSHA(oid) { t.Fatalf("invalid Git OID accepted: %q", oid) }
    }
}

func TestOA05CGitSHA256Read(t *testing.T) {
    // Empty blob IDs from Git's canonical object framing.
    for _, oid := range []string{"e69de29bb2d1d6434b8b29ae775ad8c2e48c5391", "473a0f4c3be8a93681a267e3b1e9a7dcda1185436fe141f7749120a303721813"} {
        f := &github.RepositoryContent{Type: new("file"), SHA: &oid, Encoding: new("base64"), Content: new(base64.StdEncoding.EncodeToString(nil))}
        got, _, err := inspectRepositoryFile(context.Background(), nil, "owner", "repo", "ref", "empty", f)
        if err != nil || got == nil || !got.ContentAvailable || len(got.Content) != 0 || got.Metadata != nil {
            t.Fatalf("read for %s: got=%v err=%v", oid, got, err)
        }
    }
}
