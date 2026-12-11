// Package schemahash fingerprints a Stalwart management schema
// (GET /api/schema) independently of formatting and key order, so the schema
// a provider build was generated from can be compared with the one a running
// server publishes.
package schemahash

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
)

// Sum returns the hex sha256 of the canonical JSON form of raw (object keys
// sorted, no insignificant whitespace). A gzip-compressed body is accepted.
func Sum(raw []byte) (string, error) {
	if len(raw) >= 2 && raw[0] == 0x1f && raw[1] == 0x8b {
		zr, err := gzip.NewReader(bytes.NewReader(raw))
		if err != nil {
			return "", fmt.Errorf("decompressing schema: %w", err)
		}
		if raw, err = io.ReadAll(zr); err != nil {
			return "", fmt.Errorf("decompressing schema: %w", err)
		}
	}

	var v any
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&v); err != nil {
		return "", fmt.Errorf("decoding schema: %w", err)
	}

	canonical, err := json.Marshal(v)
	if err != nil {
		return "", err
	}

	sum := sha256.Sum256(canonical)
	return hex.EncodeToString(sum[:]), nil
}
