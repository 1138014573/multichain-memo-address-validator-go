// Package validator provides zero-dependency deterministic offline validation
// for multi-chain cryptocurrency addresses and destination memo/tag requirements.
package validator

import (
	"regexp"
	"strings"
)

// Result describes the outcome of validating a destination address and optional memo.
type Result struct {
	Valid         bool   `json:"valid"`
	Family        string `json:"family"`
	MemoSensitive bool   `json:"memo_sensitive"`
	Error         string `json:"error,omitempty"`
}

type chainSpec struct {
	family        string
	pattern       *regexp.Regexp
	memoSensitive bool
}

var specs = map[string]chainSpec{
	"btc": {
		family:  "btc",
		pattern: regexp.MustCompile(`^(bc1[a-z0-9]{25,87}|[13][a-km-zA-HJ-NP-Z1-9]{25,34})$`),
	},
	"bitcoin": {
		family:  "btc",
		pattern: regexp.MustCompile(`^(bc1[a-z0-9]{25,87}|[13][a-km-zA-HJ-NP-Z1-9]{25,34})$`),
	},
	"eth": {
		family:  "evm",
		pattern: regexp.MustCompile(`^0x[0-9a-fA-F]{40}$`),
	},
	"ethereum": {
		family:  "evm",
		pattern: regexp.MustCompile(`^0x[0-9a-fA-F]{40}$`),
	},
	"evm": {
		family:  "evm",
		pattern: regexp.MustCompile(`^0x[0-9a-fA-F]{40}$`),
	},
	"sol": {
		family:  "sol",
		pattern: regexp.MustCompile(`^[1-9A-HJ-NP-Za-km-z]{32,44}$`),
	},
	"solana": {
		family:  "sol",
		pattern: regexp.MustCompile(`^[1-9A-HJ-NP-Za-km-z]{32,44}$`),
	},
	"tron": {
		family:  "tron",
		pattern: regexp.MustCompile(`^T[1-9A-HJ-NP-Za-km-z]{33}$`),
	},
	"trx": {
		family:  "tron",
		pattern: regexp.MustCompile(`^T[1-9A-HJ-NP-Za-km-z]{33}$`),
	},
	"ton": {
		family:        "ton",
		pattern:       regexp.MustCompile(`^(EQ|UQ)[A-Za-z0-9_-]{46}$`),
		memoSensitive: true,
	},
	"xrp": {
		family:        "xrp",
		pattern:       regexp.MustCompile(`^r[1-9A-HJ-NP-Za-km-z]{24,34}$`),
		memoSensitive: true,
	},
	"xlm": {
		family:        "stellar",
		pattern:       regexp.MustCompile(`^G[A-Z2-7]{55}$`),
		memoSensitive: true,
	},
	"stellar": {
		family:        "stellar",
		pattern:       regexp.MustCompile(`^G[A-Z2-7]{55}$`),
		memoSensitive: true,
	},
}

var zeroEvmPattern = regexp.MustCompile(`^0x0{40}$`)

// InspectAddress validates an address for the specified chain/family and reports
// whether a destination memo or tag may be required.
func InspectAddress(chain, address, memo string) Result {
	spec, ok := specs[strings.ToLower(strings.TrimSpace(chain))]
	if !ok {
		return Result{Valid: false, Error: "unsupported network"}
	}
	trimmed := strings.TrimSpace(address)
	if trimmed == "" || trimmed != address {
		return Result{Valid: false, Family: spec.family, MemoSensitive: spec.memoSensitive, Error: "empty or whitespace"}
	}
	if spec.family == "evm" && zeroEvmPattern.MatchString(trimmed) {
		return Result{Valid: false, Family: spec.family, MemoSensitive: spec.memoSensitive, Error: "evm zero address"}
	}
	if !spec.pattern.MatchString(trimmed) {
		return Result{Valid: false, Family: spec.family, MemoSensitive: spec.memoSensitive, Error: "invalid format"}
	}
	return Result{Valid: true, Family: spec.family, MemoSensitive: spec.memoSensitive}
}

// IsValidAddress returns true if address matches the deterministic format for chain.
func IsValidAddress(chain, address string) bool {
	return InspectAddress(chain, address, "").Valid
}
