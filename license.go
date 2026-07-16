package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

const licenseAPIURL = APIBaseURL + "/api/auth/validate"

type LicenseResponse struct {
	Valid     bool   `json:"valid"`
	Expires   string `json:"expires"`
	License   string `json:"license"`
	PlanType  string `json:"plan_type"`
	MachineID string `json:"machine_id"`
}

func validateLicense(key string) error {
	if key == "" {
		return fmt.Errorf("license_key is required")
	}

	hwid := getHWID()

	req, err := http.NewRequest("GET", licenseAPIURL, nil)
	if err != nil {
		return fmt.Errorf("failed to create license request: %w", err)
	}
	req.Header.Set("X-Sniper-Key", key)
	req.Header.Set("X-HWID", hwid)
	req.Header.Set("User-Agent", UserAgent)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to validate license: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode == 401 || resp.StatusCode == 403 {
		bodyStr := string(body)
		if strings.Contains(bodyStr, "INVALID_LICENSE") || strings.Contains(bodyStr, "Invalid or expired license key") {
			return fmt.Errorf("Invalid or expired license key")
		}
		if strings.Contains(bodyStr, "EXPIRED_LICENSE") || strings.Contains(bodyStr, "License has expired") {
			return fmt.Errorf("License has expired")
		}
		if strings.Contains(bodyStr, "REVOKED_LICENSE") {
			return fmt.Errorf("key has been revoked")
		}
		if strings.Contains(bodyStr, "License bound to another machine") {
			return fmt.Errorf("License bound to another machine")
		}
		if strings.Contains(bodyStr, "Nice Try but its not that easy") {
			return fmt.Errorf("Invalid license key")
		}
		return fmt.Errorf("Invalid or expired license key")
	}

	if resp.StatusCode != 200 {
		return fmt.Errorf("Invalid server response (status %d)", resp.StatusCode)
	}

	var licResp LicenseResponse
	if err := json.Unmarshal(body, &licResp); err != nil {
		return fmt.Errorf("Failed to read server response: %w", err)
	}

	if !licResp.Valid {
		return fmt.Errorf("Invalid or expired license key")
	}

	fmt.Printf("License: %s\nExpires: %s\n", licResp.License, licResp.Expires)
	return nil
}

func getHWID() string {
	// Try to read saved HWID
	if data, err := os.ReadFile(".hwid"); err == nil {
		hwid := strings.TrimSpace(string(data))
		if hwid != "" {
			return hwid
		}
	}

	// Generate from MAC address / machine info
	hwid := generateHWID()

	// Save for next run
	if err := os.WriteFile(".hwid", []byte(hwid), 0600); err != nil {
		fmt.Printf("WARNING: failed to save HWID: %v\n", err)
	}
	return hwid
}

func generateHWID() string {
	// Read MAC addresses from system
	hostname, _ := os.Hostname()
	
	// Simple hash of hostname + some system info
	combined := hostname + "-shulker"
	var hash uint64 = 14695981039346656037
	for _, b := range []byte(combined) {
		hash ^= uint64(b)
		hash *= 1099511628211
	}
	return fmt.Sprintf("%016x", hash)
}

// validateServerResponse checks for common error patterns
func validateServerResponse(body []byte) error {
	bodyStr := string(body)

	errorPatterns := map[string]string{
		"VALIDATION_FAILED":       "Validation failed",
		"Invalid data field":      "Invalid data field in response",
		"Failed to normalize":     "Failed to normalize data field",
		"unexpected_response":     "unexpected response",
	}

	for pattern, msg := range errorPatterns {
		if strings.Contains(bodyStr, pattern) {
			return fmt.Errorf(msg)
		}
	}
	return nil
}

// extractStatusSnippet extracts a snippet from response for error reporting
func extractStatusSnippet(body []byte, maxLen int) string {
	s := string(body)
	re := regexp.MustCompile(`[^\x20-\x7E]`)
	s = re.ReplaceAllString(s, "")
	if len(s) > maxLen {
		return s[:maxLen]
	}
	return s
}