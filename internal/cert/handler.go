package cert

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"

	"github.com/yourname/backend/internal/common"
)

type CertificateResponse struct {
	SerialNumber string `json:"serialNumber"`
	Hash         string `json:"authenticityHash"`
	IssuedBy     string `json:"issuedBy"`
}

func GenerateDigitalCertificate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		common.SendError(w, "Method not allowed", r.URL.Path, http.StatusMethodNotAllowed)
		return
	}

	// URL format: /api/certificates/{serialNumber}
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 4 {
		common.SendError(w, "Invalid serial number", r.URL.Path, http.StatusBadRequest)
		return
	}

	serialNumber := parts[3]

	// Generate a deterministic or cryptographic hash based on serial and secret
	secretKey := "zenith_luxury_secret"
	data := fmt.Sprintf("%s:%s", serialNumber, secretKey)
	hash := sha256.Sum256([]byte(data))
	hashString := hex.EncodeToString(hash[:])

	response := CertificateResponse{
		SerialNumber: serialNumber,
		Hash:         hashString,
		IssuedBy:     "ZENITH Authentic Verification System",
	}

	common.SendSuccess(w, "Digital Certificate fetched", response, http.StatusOK)
}
