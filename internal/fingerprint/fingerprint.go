package fingerprint

import (
	"crypto/sha256"
	"encoding/hex"
)

func Fingerprint(questionText string, choiceTexts []string) string {
	normalised := Normalise(questionText)

	sorted := make([]string, len(choiceTexts))
	copy(sorted, choiceTexts)
	for i := range sorted {
		sorted[i] = Normalise(sorted[i])
	}

	combined := normalised + "|" + JoinSorted(sorted)

	hash := sha256.Sum256([]byte(combined))
	return hex.EncodeToString(hash[:])
}

func Normalise(s string) string {
	b := []byte(s)
	var out []byte
	lastWasSpace := false
	for _, c := range b {
		if c == ' ' || c == '\t' || c == '\n' || c == '\r' {
			if !lastWasSpace {
				out = append(out, ' ')
				lastWasSpace = true
			}
		} else if c >= 'A' && c <= 'Z' {
			out = append(out, c+32)
			lastWasSpace = false
		} else {
			out = append(out, c)
			lastWasSpace = false
		}
	}
	return string(out)
}

func JoinSorted(strs []string) string {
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
	return result
}
