package github

import (
	"context"
	"fmt"

	"github.com/github/github-mcp-server/v2/pkg/ifc"
	"github.com/github/github-mcp-server/v2/pkg/inventory"
	"github.com/github/github-mcp-server/v2/pkg/scopes"
	"github.com/github/github-mcp-server/v2/pkg/translations"
	"github.com/github/github-mcp-server/v2/pkg/utils"
	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type SourceBatchInput struct {
	Owner    string   `json:"owner"`
	Repo     string   `json:"repo"`
	Commit   string   `json:"commit"`
	Paths    []string `json:"paths"`
	MaxBytes int      `json:"max_bytes"`
}
type SourceBatchOutput struct {
	Commit string           `json:"commit"`
	Rows   []SourceBatchRow `json:"rows"`
}

// GetSourceBatch reads regular blobs reachable at exact paths in a pinned commit.
// Authorization and repository visibility use the existing per-request client.
func GetSourceBatch(t translations.TranslationHelperFunc) inventory.ServerTool {
	return NewTool[SourceBatchInput, *SourceBatchOutput](
		ToolsetMetadataRepos,
		mcp.Tool{
			Name:        "get_source_batch",
			Description: t("TOOL_GET_SOURCE_BATCH_DESCRIPTION", "Read a bounded batch of verified regular Git blobs at an exact commit. Returns base64 content, Git OID, mode, size and SHA-256."),
			Annotations: &mcp.ToolAnnotations{Title: "Get verified source batch", ReadOnlyHint: true},
			InputSchema: &jsonschema.Schema{
				Type: "object",
				Properties: map[string]*jsonschema.Schema{
					"owner":     {Type: "string", Description: "Repository owner"},
					"repo":      {Type: "string", Description: "Repository name"},
					"commit":    {Type: "string", Description: "Full lowercase Git commit OID (40 or 64 hex characters)"},
					"paths":     {Type: "array", Items: &jsonschema.Schema{Type: "string"}, Description: "1 to 32 unique exact regular file paths"},
					"max_bytes": {Type: "integer", Description: "Maximum total raw bytes, 1 to 42000"},
				},
				Required: []string{"owner", "repo", "commit", "paths", "max_bytes"},
			},
		},
		scopes.PublicRead(scopes.Repo),
		func(ctx context.Context, deps ToolDependencies, _ *mcp.CallToolRequest, input SourceBatchInput) (*mcp.CallToolResult, *SourceBatchOutput, error) {
			if input.Owner == "" || input.Repo == "" || !sourceBatchOIDValid(input.Commit) {
				return utils.NewToolResultError("invalid repository or commit pin"), nil, nil
			}
			if err := validateSourceBatch(input.Paths, input.MaxBytes); err != nil {
				return utils.NewToolResultError(err.Error()), nil, nil
			}
			client, err := deps.GetClient(ctx)
			if err != nil {
				return utils.NewToolResultError("failed to get GitHub client"), nil, nil
			}
			commit, resp, err := client.Git.GetCommit(ctx, input.Owner, input.Repo, input.Commit)
			if resp != nil && resp.Body != nil {
				_ = resp.Body.Close()
			}
			if err != nil || commit == nil || commit.GetSHA() != input.Commit || commit.GetTree() == nil {
				return utils.NewToolResultError("failed to verify exact commit"), nil, nil
			}
			treeOID := commit.GetTree().GetSHA()
			if !sourceBatchOIDValid(treeOID) {
				return utils.NewToolResultError("invalid commit tree OID"), nil, nil
			}
			tree, resp, err := client.Git.GetTree(ctx, input.Owner, input.Repo, treeOID, true)
			if resp != nil && resp.Body != nil {
				_ = resp.Body.Close()
			}
			if err != nil || tree == nil || tree.GetTruncated() || tree.GetSHA() != treeOID {
				return utils.NewToolResultError("failed to read complete pinned tree"), nil, nil
			}
			entries := map[string]sourceBatchEntry{}
			wanted := map[string]bool{}
			for _, p := range input.Paths {
				wanted[p] = true
			}
			for _, e := range tree.Entries {
				if e == nil || !wanted[e.GetPath()] {
					continue
				}
				if _, exists := entries[e.GetPath()]; exists {
					return utils.NewToolResultError("duplicate tree entry"), nil, nil
				}
				if e.GetType() != "blob" || e.Size == nil {
					return utils.NewToolResultError("unsupported or unknown-size tree entry"), nil, nil
				}
				entries[e.GetPath()] = sourceBatchEntry{OID: e.GetSHA(), Mode: e.GetMode(), Size: e.GetSize()}
			}
			rows, err := buildSourceBatch(ctx, input.Paths, input.MaxBytes, entries, func(ctx context.Context, oid string) ([]byte, error) {
				b, r, err := client.Git.GetBlobRaw(ctx, input.Owner, input.Repo, oid)
				if r != nil && r.Body != nil {
					_ = r.Body.Close()
				}
				if err != nil {
					return nil, fmt.Errorf("Git blob read failed: %w", err)
				}
				return b, nil
			})
			if err != nil {
				return utils.NewToolResultError(err.Error()), nil, nil
			}
			out := &SourceBatchOutput{Commit: input.Commit, Rows: rows}
			result := attachRepoVisibilityIFCLabel(ctx, deps, client, input.Owner, input.Repo, MarshalledTextResult(out), ifc.LabelGetFileContents)
			return result, out, nil
		},
	)
}
