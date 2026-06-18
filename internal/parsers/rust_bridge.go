// Package parsers — Go bridge to Rust parser crate
// Spec: §1 Rust parsers, §3 data parsing
package parsers

import (
	"bytes"
	"encoding/json"
	"os/exec"
)

// ParsedChunk mirrors Rust ares_parser::ParsedChunk.
type ParsedChunk struct {
	Source      string          `json:"source"`
	ContentType string          `json:"content_type"`
	Text        string          `json:"text"`
	Metadata    json.RawMessage `json:"metadata"`
}

// ParseViaRust invokes the Rust parser binary if available.
func ParseViaRust(source, contentType string, data []byte) ([]ParsedChunk, error) {
	path, err := exec.LookPath("ares-parser")
	if err != nil {
		// Fallback: inline parse
		return []ParsedChunk{{
			Source: source, ContentType: contentType,
			Text: string(data), Metadata: json.RawMessage(`{}`),
		}}, nil
	}
	cmd := exec.Command(path)
	cmd.Stdin = bytes.NewReader(data)
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	var chunks []ParsedChunk
	if err := json.Unmarshal(out, &chunks); err != nil {
		return []ParsedChunk{{Source: source, ContentType: contentType, Text: string(out)}}, nil
	}
	return chunks, nil
}
