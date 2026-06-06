package main

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/publishwith-ai/publishwithai-cli/internal/clipub"
)

// resolveSlug maps a user-facing slug to its artifact_id via GET /artifacts.
// set_published (and other id-keyed actions) need the id, while users think in
// slugs; this is the only client-side composition the CLI performs.
func resolveSlug(cl *clipub.Client, slug string) (string, error) {
	raw, err := cl.ListArtifacts(slug)
	if err != nil {
		return "", err
	}
	var items []struct {
		ArtifactID string `json:"artifact_id"`
		Slug       string `json:"slug"`
	}
	if err := json.Unmarshal(raw, &items); err != nil {
		return "", err
	}
	for _, it := range items {
		if it.Slug == slug {
			return it.ArtifactID, nil
		}
	}
	return "", fmt.Errorf("artifact %q not found", slug)
}

// parseArgs builds an argument map from repeated --arg key=value (string) and
// --arg-json key=<json> (parsed) flags.
func parseArgs(strs, jsons []string) (map[string]any, error) {
	out := make(map[string]any, len(strs)+len(jsons))
	for _, kv := range strs {
		k, v, ok := strings.Cut(kv, "=")
		if !ok || k == "" {
			return nil, fmt.Errorf("invalid --arg %q, want key=value", kv)
		}
		out[k] = v
	}
	for _, kv := range jsons {
		k, v, ok := strings.Cut(kv, "=")
		if !ok || k == "" {
			return nil, fmt.Errorf("invalid --arg-json %q, want key=<json>", kv)
		}
		var parsed any
		if err := json.Unmarshal([]byte(v), &parsed); err != nil {
			return nil, fmt.Errorf("invalid JSON for %q: %w", k, err)
		}
		out[k] = parsed
	}
	return out, nil
}

// humanList renders the artifact list array as one line per artifact.
func humanList(raw json.RawMessage) string {
	var items []struct {
		Name    string `json:"name"`
		Slug    string `json:"slug"`
		Version int    `json:"version"`
		URL     string `json:"url"`
	}
	if err := json.Unmarshal(raw, &items); err != nil || len(items) == 0 {
		return "no artifacts"
	}
	var b strings.Builder
	for _, it := range items {
		fmt.Fprintf(&b, "%s\t%s\t(v%d)\t%s\n", it.Slug, it.Name, it.Version, it.URL)
	}
	return strings.TrimRight(b.String(), "\n")
}

// jsonField extracts a top-level string field from a raw JSON object.
func jsonField(raw json.RawMessage, field string) string {
	var m map[string]any
	if json.Unmarshal(raw, &m) != nil {
		return ""
	}
	s, _ := m[field].(string)
	return s
}
