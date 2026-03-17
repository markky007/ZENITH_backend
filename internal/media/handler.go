package media

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/yourname/backend/internal/common"
)

type PresignedURLRequest struct {
	Filename    string `json:"filename" validate:"required"`
	ContentType string `json:"contentType" validate:"required"`
}

type PresignedURLResponse struct {
	UploadURL string `json:"uploadUrl"`
	FileKey   string `json:"fileKey"`
	ExpiresIn int    `json:"expiresIn"`
}

func GeneratePresignedURL(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		common.SendError(w, "Method not allowed", r.URL.Path, http.StatusMethodNotAllowed)
		return
	}

	var req PresignedURLRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		common.SendError(w, "Invalid request payload", r.URL.Path, http.StatusBadRequest)
		return
	}

	// In a real application, you would use AWS SDK:
	// svc := s3.New(sess)
	// req, _ := svc.PutObjectRequest(&s3.PutObjectInput{ Bucket: "luxury-media", Key: key })
	// urlStr, err := req.Presign(15 * time.Minute)

	fileKey := fmt.Sprintf("products/%s-%s", uuid.New().String(), req.Filename)
	mockURL := fmt.Sprintf("https://s3.amazonaws.com/luxury-zenith-bucket/%s?X-Amz-Signature=mock&Expires=%d", fileKey, time.Now().Add(15*time.Minute).Unix())

	response := PresignedURLResponse{
		UploadURL: mockURL,
		FileKey:   fileKey,
		ExpiresIn: 900,
	}

	common.SendSuccess(w, "Presigned URL generated successfully", response, http.StatusOK)
}
