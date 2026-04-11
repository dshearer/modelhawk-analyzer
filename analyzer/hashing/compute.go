package hashing

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"

	"github.com/gowebpki/jcs"
)

func Compute(v any) ([]byte, error) {
	// convert msg to JSON
	noncanonJSON, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal for hashing: %w", err)
	}

	// convert to canonical JSON
	canonJSON, err := jcs.Transform(noncanonJSON)
	if err != nil {
		return nil, fmt.Errorf("failed to convert JSON to canonical form: %w", err)
	}

	// compute hash
	h := sha256.Sum256(canonJSON)

	return h[:], nil
}
