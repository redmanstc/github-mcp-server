package github

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/github/github-mcp-server/v2/pkg/translations"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
)

func TestSourceBatchHandler(t *testing.T) {
	for _, tc := range []struct {
		name                                                       string
		denied, truncated, wrongCommit, wrongTree, tamper, private bool
		wantBlobs                                                  int
	}{
		{name: "public", wantBlobs: 1},
		{name: "private", private: true, wantBlobs: 1},
		{name: "authorization denied", denied: true},
		{name: "truncated tree", truncated: true},
		{name: "wrong commit", wrongCommit: true},
		{name: "wrong tree", wrongTree: true},
		{name: "tampered blob", tamper: true, wantBlobs: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			commit, tree := strings.Repeat("a", 40), strings.Repeat("b", 40)
			data := []byte{0, 255, 10}
			oid := fixtureOID(data, false)
			blobs := 0
			backend := MockHTTPClientWithHandlers(map[string]http.HandlerFunc{"": func(w http.ResponseWriter, r *http.Request) {
				require.Equal(t, http.MethodGet, r.Method)
				switch r.URL.Path {
				case "/repos/owner/repo/git/commits/" + commit:
					if tc.denied {
						http.Error(w, "forbidden", 403)
						return
					}
					got := commit
					if tc.wrongCommit {
						got = strings.Repeat("c", 40)
					}
					mockResponse(t, 200, map[string]any{"sha": got, "tree": map[string]any{"sha": tree}})(w, r)
				case "/repos/owner/repo/git/trees/" + tree:
					got := tree
					if tc.wrongTree {
						got = strings.Repeat("d", 40)
					}
					mockResponse(t, 200, map[string]any{"sha": got, "truncated": tc.truncated, "tree": []map[string]any{
						{"path": "a", "mode": "100644", "type": "blob", "sha": oid, "size": len(data)},
						{"path": "b", "mode": "100755", "type": "blob", "sha": oid, "size": len(data)},
					}})(w, r)
				case "/repos/owner/repo/git/blobs/" + oid:
					blobs++
					if tc.tamper {
						_, _ = w.Write([]byte("bad"))
						return
					}
					_, _ = w.Write(data)
				case "/repos/owner/repo":
					mockResponse(t, 200, map[string]any{"private": tc.private})(w, r)
				default:
					t.Errorf("unexpected request %s", r.URL.Path)
					http.NotFound(w, r)
				}
			}})
			deps := BaseDeps{Client: mustNewGHClient(t, backend), featureChecker: featureCheckerFor(FeatureFlagIFCLabels)}
			tool := GetSourceBatch(translations.NullTranslationHelper)
			req := createMCPRequest(map[string]any{"owner": "owner", "repo": "repo", "commit": commit, "paths": []string{"a", "b"}, "max_bytes": 6})
			result, err := tool.Handler(deps)(ContextWithDeps(context.Background(), deps), &req)
			require.NoError(t, err)
			require.NotNil(t, result)
			require.Equal(t, tc.wantBlobs, blobs)
			if tc.denied || tc.truncated || tc.wrongCommit || tc.wrongTree || tc.tamper {
				require.True(t, result.IsError)
				return
			}
			require.False(t, result.IsError)
			require.NotEmpty(t, result.Content)
			txt, ok := result.Content[0].(*mcp.TextContent)
			require.True(t, ok)
			var out SourceBatchOutput
			require.NoError(t, json.Unmarshal([]byte(txt.Text), &out))
			require.Equal(t, commit, out.Commit)
			require.Len(t, out.Rows, 2)
			require.Equal(t, "AP8K", out.Rows[0].Data)
			require.Equal(t, "100755", out.Rows[1].Mode)
			require.Contains(t, result.Meta, "ifc")
		})
	}
}
