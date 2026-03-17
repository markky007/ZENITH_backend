package middleware

import (
	"bytes"
	"encoding/json"
	"io/ioutil"
	"log"
	"net/http"

	"github.com/google/uuid"
	"github.com/yourname/backend/internal/audit"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)


// AuditLog captures request data and logs it asynchronously
func AuditLog(db *gorm.DB) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			var bodyBytes []byte
			if r.Body != nil {
				bodyBytes, _ = ioutil.ReadAll(r.Body)
			}
			r.Body = ioutil.NopCloser(bytes.NewBuffer(bodyBytes))

			var userID uuid.UUID
			if val := r.Context().Value(UserContextKey); val != nil {
				claims := val.(*Claims)
				userID = claims.Sub
			}

			maskedPayload := maskPayload(bodyBytes)
			payloadJSON, _ := json.Marshal(maskedPayload)

			go func(action, ip string, payload []byte, uid uuid.UUID) {
				auditRecord := &audit.AuditLog{
					UserID:    uid,
					Action:    action,
					IPAddress: ip,
					Payload:   datatypes.JSON(payload),
				}
				if err := db.Create(auditRecord).Error; err != nil {
					log.Printf("Failed to create audit log: %v", err)
				}
			}(r.Method+" "+r.URL.Path, r.RemoteAddr, payloadJSON, userID)


			next.ServeHTTP(w, r)
		}
	}
}

func maskPayload(body []byte) map[string]interface{} {
	if len(body) == 0 {
		return map[string]interface{}{}
	}

	var data map[string]interface{}
	if err := json.Unmarshal(body, &data); err != nil {
		return map[string]interface{}{"raw": string(body)}
	}

	for k := range data {
		lowerK := k // could strings.ToLower
		if lowerK == "password" || lowerK == "token" || lowerK == "secret" {
			data[k] = "******"
		}
	}

	return data
}
