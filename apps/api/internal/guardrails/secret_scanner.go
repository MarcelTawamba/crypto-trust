package guardrails

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"strings"
	"unicode"

	"github.com/tyler-smith/go-bip39/wordlists"
)

const maxScanBodyBytes = 1 << 20 // 1 MiB

var (
	bip39Words map[string]struct{}

	// Forbidden JSON key names after stripping underscores, hyphens, and lowercasing.
	forbiddenKeys = map[string]string{
		"privatekey":    "forbidden field name (private_key)",
		"seedphrase":    "forbidden field name (seed_phrase)",
		"mnemonic":      "forbidden field name (mnemonic)",
		"xpriv":         "forbidden field name (xpriv)",
		"xprv":          "forbidden field name (xprv)",
		"locationhint":  "forbidden field name (plaintext location_hint; use encrypted_location_hint)",
		"plaintexthint": "forbidden field name (plaintext_hint)",
		"recoverywords": "forbidden field name (recovery_words)",
	}

	// Keys explicitly permitted to hold 64-hex digests/hashes (never raw private keys).
	allowlisted64HexKeys = map[string]bool{
		"deploymenttxhash": true,
		"sha256hash":       true,
		"tokenhash":        true,
		"iphash":           true,
		"txhash":           true,
	}

	re64Hex   = regexp.MustCompile(`^(?:0x)?[0-9a-fA-F]{64}$`)
	reExtPriv = regexp.MustCompile(`\b(?:xprv|yprv|zprv|tprv|uprv|vprv)[1-9A-HJ-NP-Za-km-z]{20,}\b`)
	rePEMKey  = regexp.MustCompile(`-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----`)
)

func init() {
	bip39Words = make(map[string]struct{}, len(wordlists.English))
	for _, w := range wordlists.English {
		bip39Words[w] = struct{}{}
	}
}

func normalizeKey(key string) string {
	var b strings.Builder
	b.Grow(len(key))
	for _, r := range strings.ToLower(key) {
		if r == '_' || r == '-' || unicode.IsSpace(r) {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// ScanPayload inspects a raw JSON payload for forbidden key material without
// returning or exposing the offending value. Returns ("", true) when clean.
func ScanPayload(raw []byte) (string, bool) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return "", true
	}

	var parsed any
	if err := json.Unmarshal(trimmed, &parsed); err != nil {
		// Fall back to scanning raw text conservatively if body is non-JSON.
		if reason := scanStringValue("", string(trimmed)); reason != "" {
			return reason, false
		}
		return "", true
	}

	if reason := scanNode("", parsed); reason != "" {
		return reason, false
	}
	return "", true
}

func scanNode(key string, node any) string {
	switch v := node.(type) {
	case map[string]any:
		for k, child := range v {
			norm := normalizeKey(k)
			if reason, bad := forbiddenKeys[norm]; bad {
				return reason
			}
			if reason := scanNode(norm, child); reason != "" {
				return reason
			}
		}
	case []any:
		for _, item := range v {
			if reason := scanNode(key, item); reason != "" {
				return reason
			}
		}
	case string:
		return scanStringValue(key, v)
	}
	return ""
}

func scanStringValue(normKey string, val string) string {
	s := strings.TrimSpace(val)
	if s == "" {
		return ""
	}

	if rePEMKey.MatchString(s) {
		return "detected PEM-encoded private key material"
	}

	if reExtPriv.MatchString(s) {
		return "detected extended private key (xprv/yprv/zprv/tprv)"
	}

	if re64Hex.MatchString(s) && !allowlisted64HexKeys[normKey] {
		return "detected 64-character hex string resembling a raw private key"
	}

	if containsBIP39Mnemonic(s) {
		return "detected sequence resembling a BIP-39 mnemonic seed phrase"
	}

	return ""
}

// containsBIP39Mnemonic scans contiguous runs of lowercase alphabetic words.
// If a run contains a window of 12, 15, 18, 21, or 24 tokens where >= 90%
// (or >= 11 of 12) belong to the official English BIP-39 wordlist, flag it.
func containsBIP39Mnemonic(s string) bool {
	tokens := strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return unicode.IsSpace(r) || r == ',' || r == ';' || r == '\n' || r == '\r' || r == '\t'
	})
	if len(tokens) < 12 {
		return false
	}

	// Build a slice of whether each token is a pure alpha word in BIP-39.
	// Any token with digits/punctuation breaks an alpha-only mnemonic run,
	// avoiding false positives on prose containing numbers or URLs.
	isAlpha := make([]bool, len(tokens))
	isBIP39 := make([]bool, len(tokens))
	for i, tok := range tokens {
		tok = strings.Trim(tok, ".!?'\"()")
		if tok == "" {
			continue
		}
		pureAlpha := true
		for _, r := range tok {
			if r < 'a' || r > 'z' {
				pureAlpha = false
				break
			}
		}
		if !pureAlpha {
			continue
		}
		isAlpha[i] = true
		if _, ok := bip39Words[tok]; ok {
			isBIP39[i] = true
		}
	}

	windowSizes := []int{24, 21, 18, 15, 12}
	for _, w := range windowSizes {
		if len(tokens) < w {
			continue
		}
		threshold := (w*9 + 9) / 10 // ceil(0.9 * w): 11/12, 14/15, 17/18, 19/21, 22/24
		for start := 0; start <= len(tokens)-w; start++ {
			alphaCount := 0
			bipCount := 0
			for j := start; j < start+w; j++ {
				if isAlpha[j] {
					alphaCount++
				}
				if isBIP39[j] {
					bipCount++
				}
			}
			if alphaCount == w && bipCount >= threshold {
				return true
			}
		}
	}

	return false
}

// SecretScannerMiddleware rejects mutating requests containing forbidden secret
// material with HTTP 422 without logging or echoing the rejected value.
func SecretScannerMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost, http.MethodPut, http.MethodPatch:
		default:
			next.ServeHTTP(w, r)
			return
		}

		if r.Body == nil {
			next.ServeHTTP(w, r)
			return
		}

		limited := io.LimitReader(r.Body, maxScanBodyBytes+1)
		body, err := io.ReadAll(limited)
		_ = r.Body.Close()
		if err != nil {
			writeViolation(w, http.StatusBadRequest, "unable to read request body")
			return
		}
		if len(body) > maxScanBodyBytes {
			writeViolation(w, http.StatusRequestEntityTooLarge, "request body exceeds 1 MiB guardrail limit")
			return
		}

		if reason, ok := ScanPayload(body); !ok {
			writeViolation(w, http.StatusUnprocessableEntity, reason)
			return
		}

		r.Body = io.NopCloser(bytes.NewReader(body))
		next.ServeHTTP(w, r)
	})
}

func writeViolation(w http.ResponseWriter, status int, reason string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"error":  "forbidden_secret_material",
		"code":   "ZERO_CUSTODY_VIOLATION",
		"reason": reason,
	})
}
