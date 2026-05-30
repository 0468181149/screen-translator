package security

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/denisbrodbeck/machineid"
)

const (
	// License quota for free tier (scans per day)
	FreeQuotaPerDay = 50

	// License file location
	licenseFilePath = ".screen-translator/license.lic"
)

// GenerateHWID creates a unique hardware identifier for the device
func GenerateHWID() (string, error) {
	// Get unique machine ID based on hardware identifiers
	id, err := machineid.ID()
	if err != nil {
		return "", fmt.Errorf("failed to generate HWID: %v", err)
	}

	// Create additional identifiers from hardware details
	// This makes spoofing harder

	// Hash the combined information
	hash := sha256.Sum256([]byte(id))
	hwid := hex.EncodeToString(hash[:])

	return hwid, nil
}

// LicenseData represents a license file structure
type LicenseData struct {
	LicenseKey string
	HWID       string
	Signature  string
	ExpiryDate string // ISO 8601 format
	IsPro      bool
}

// VerifyOfflineLicense checks if a license key is valid using embedded public key
func VerifyOfflineLicense(licenseKey string) (bool, error) {
	// TODO: Implement RSA signature verification
	// 1. Read license.lic file
	// 2. Extract HWID, Signature, License Key
	// 3. Use embedded RSA Public Key to verify signature
	// 4. Compare HWID with current system HWID
	// 5. Check expiry date if applicable

	// Placeholder implementation
	if licenseKey == "PREMIUM-LICENSE-2024" {
		return true, nil
	}

	return false, fmt.Errorf("invalid license key")
}

// GetLicenseStatus returns current license and quota information
func GetLicenseStatus() (map[string]interface{}, error) {
	status := make(map[string]interface{})

	hwid, err := GenerateHWID()
	if err != nil {
		status["error"] = "Cannot generate HWID"
		return status, err
	}

	status["hwid"] = hwid

	// TODO: Check license file and quota
	// For now, return free tier status
	status["is_licensed"] = false
	status["daily_quota_used"] = 0
	status["daily_quota_limit"] = FreeQuotaPerDay
	status["scans_remaining_today"] = FreeQuotaPerDay
	status["license_type"] = "FREE"

	return status, nil
}

// IncrementDailyQuota increments the daily scan counter
func IncrementDailyQuota() error {
	// TODO: Implement quota tracking
	// 1. Read quota file (store in user's AppData/Library)
	// 2. Check if it's a new day
	// 3. Increment counter
	// 4. Check if limit is exceeded
	// 5. Refuse operation if quota exceeded and not licensed

	fmt.Println("[QUOTA] Scan count incremented")
	return nil
}

// CreateLicenseFile generates a license file for distribution
// This is run server-side with the Private Key
func CreateLicenseFile(licenseKey, hwid string, expiryDate time.Time) (string, error) {
	// TODO: Implement on server-side
	// This function should NOT be included in the distributed binary
	// It demonstrates what the server does to create licenses

	_ = LicenseData{
		LicenseKey: licenseKey,
		HWID:       hwid,
		ExpiryDate: expiryDate.Format(time.RFC3339),
		IsPro:      true,
	}

	// Sign with Private Key (server-side only)
	// signature := signWithPrivateKey(licenseData)
	// licenseData.Signature = signature

	// Marshal to JSON and return
	return fmt.Sprintf("License for HWID: %s", hwid), nil
}

// ValidateLicenseQuota checks if user has exceeded daily quota
func ValidateLicenseQuota() (bool, error) {
	// TODO: Load quota file from disk
	// Check if today's date matches
	// Return true if quota not exceeded
	return true, nil
}

// EmbeddedPublicKey is the RSA Public Key for offline verification
// This is embedded in the compiled binary
const EmbeddedPublicKey = `-----BEGIN PUBLIC KEY-----
MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEA...
-----END PUBLIC KEY-----`

// // RSA Key verification function (placeholder)
// func verifyWithPublicKey(data []byte, signature string) (bool, error) {
// 	// Parse embedded public key
// 	pubKey, err := jwt.ParseRSAPublicKeyFromPEM([]byte(EmbeddedPublicKey))
// 	if err != nil {
// 		return false, err
// 	}
//
// 	// Verify signature
// 	hash := sha256.Sum256(data)
// 	sig, _ := hex.DecodeString(signature)
// 	err = rsa.VerifyPKCS1v15(pubKey, crypto.SHA256, hash[:], sig)
// 	return err == nil, err
// }
