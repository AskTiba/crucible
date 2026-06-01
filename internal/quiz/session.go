package quiz

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/google/uuid"
)

func newID() string {
	return uuid.New().String()
}

func timestamp() string {
	return time.Now().UTC().Format(time.RFC3339)
}

// Fingerprint generates a SHA-256 fingerprint for deduplication.
// Normalises: trim whitespace, lowercase, collapse spaces, sort choices.
func Fingerprint(questionText string, choiceTexts []string) string {
	// Normalise question text
	normalised := normalise(questionText)

	// Sort and normalise choices
	sorted := make([]string, len(choiceTexts))
	copy(sorted, choiceTexts)
	for i := range sorted {
		sorted[i] = normalise(sorted[i])
	}

	// Combine
	combined := normalised + "|" + joinSorted(sorted)

	hash := sha256.Sum256([]byte(combined))
	return hex.EncodeToString(hash[:])
}

func normalise(s string) string {
	// Lowercase
	b := []byte(s)
	// Collapse whitespace and lowercase in one pass
	var out []byte
	lastWasSpace := false
	for _, c := range b {
		if c == ' ' || c == '\t' || c == '\n' || c == '\r' {
			if !lastWasSpace {
				out = append(out, ' ')
				lastWasSpace = true
			}
		} else if c >= 'A' && c <= 'Z' {
			out = append(out, c+32) // to lowercase
			lastWasSpace = false
		} else {
			out = append(out, c)
			lastWasSpace = false
		}
	}
	return string(out)
}

func joinSorted(strs []string) string {
	// Simple bubble sort for small arrays (choices are typically 2-6 items)
	n := len(strs)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			if strs[j] > strs[j+1] {
				strs[j], strs[j+1] = strs[j+1], strs[j]
			}
		}
	}
	result := ""
	for i, s := range strs {
		if i > 0 {
			result += "|"
		}
		result += s
	}
	// This is inefficient for large strings but choices are short
	return result
}

var _ = fmt.Sprintf // keep import
