// Package utils — shared utilities
package utils

import (
	"net/mail"
	"regexp"
	"strings"
)

var usernameRe = regexp.MustCompile(`^[a-zA-Z0-9._-]{2,32}$`)

// DetectTargetType infers OSINT target type.
func DetectTargetType(target string) string {
	target = strings.TrimSpace(target)
	if strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://") {
		return "url"
	}
	if _, err := mail.ParseAddress(target); err == nil {
		return "email"
	}
	if strings.HasPrefix(target, "0x") && len(target) == 42 {
		return "crypto_eth"
	}
	if strings.HasPrefix(target, "bc1") || strings.HasPrefix(target, "1") || strings.HasPrefix(target, "3") {
		return "crypto_btc"
	}
	if strings.HasPrefix(target, "+") || regexp.MustCompile(`^\d{7,15}$`).MatchString(target) {
		return "phone"
	}
	if strings.Contains(target, ".") && !strings.Contains(target, " ") {
		return "domain"
	}
	if usernameRe.MatchString(target) {
		return "username"
	}
	return "unknown"
}

// CollectorsForTarget suggests collectors for a target type.
func CollectorsForTarget(targetType string) []string {
	switch targetType {
	case "email":
		return []string{"email", "username", "passive_recon", "darkweb"}
	case "phone":
		return []string{"phone", "passive_recon"}
	case "domain":
		return []string{"passive_recon", "disinfo", "canary"}
	case "crypto_eth", "crypto_btc":
		return []string{"crypto"}
	case "username":
		return []string{"username", "email", "messenger", "image"}
	case "url":
		return []string{"disinfo", "image", "passive_recon"}
	default:
		return []string{"username", "passive_recon"}
	}
}
