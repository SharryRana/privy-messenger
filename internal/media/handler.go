package media

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/privatemessenger/backend/internal/auth"
)

// Handler serves /api/v1/media/...
type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup, authMiddleware gin.HandlerFunc) {
	media := rg.Group("/media", authMiddleware)
	media.POST("/upload", h.InitiateUpload)
	media.POST("/upload/:attachment_id/confirm", h.ConfirmUpload)
	media.GET("/attachments/:attachment_id/download", h.GetDownloadURL)
}

// InitiateUpload handles POST /api/v1/media/upload
func (h *Handler) InitiateUpload(c *gin.Context) {
	actor := auth.MustGetActor(c)
	var body struct {
		ClientUploadID *string `json:"client_upload_id"`
		MIMEType       string  `json:"mime_type"`
		SizeBytes      int64   `json:"size_bytes"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		apiError(c, http.StatusBadRequest, "invalid_request", "Invalid request body.")
		return
	}
	if body.MIMEType == "" || body.SizeBytes <= 0 {
		apiError(c, http.StatusBadRequest, "invalid_request", "mime_type and size_bytes are required.")
		return
	}

	var clientUploadID *uuid.UUID
	if body.ClientUploadID != nil {
		parsed, err := uuid.Parse(*body.ClientUploadID)
		if err != nil {
			apiError(c, http.StatusBadRequest, "invalid_request", "Invalid client_upload_id.")
			return
		}
		clientUploadID = &parsed
	}

	att, uploadURL, err := h.svc.InitiateUpload(c.Request.Context(), InitiateInput{
		UploaderUserID: actor.UserID,
		ClientUploadID: clientUploadID,
		MIMEType:       body.MIMEType,
		SizeBytes:      body.SizeBytes,
	})
	if errors.Is(err, ErrTooLarge) {
		apiError(c, http.StatusRequestEntityTooLarge, "payload_too_large", "File exceeds maximum allowed size.")
		return
	}
	if err != nil {
		apiError(c, http.StatusInternalServerError, "internal_error", "Could not initiate upload.")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{
		"attachment_id": att.ID,
		"upload_url":    uploadURL,
		"storage_key":   att.StorageKey,
	}})
}

// ConfirmUpload handles POST /api/v1/media/upload/:attachment_id/confirm
func (h *Handler) ConfirmUpload(c *gin.Context) {
	actor := auth.MustGetActor(c)
	attID, err := uuid.Parse(c.Param("attachment_id"))
	if err != nil {
		apiError(c, http.StatusBadRequest, "invalid_request", "Invalid attachment ID.")
		return
	}
	var body struct {
		SHA256 string `json:"sha256_ciphertext"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.SHA256 == "" {
		apiError(c, http.StatusBadRequest, "invalid_request", "sha256_ciphertext is required.")
		return
	}

	att, err := h.svc.ConfirmUpload(c.Request.Context(), attID, actor.UserID, body.SHA256)
	if errors.Is(err, ErrNotFound) {
		apiError(c, http.StatusNotFound, "attachment_not_found", "Attachment not found.")
		return
	}
	if err != nil {
		apiError(c, http.StatusInternalServerError, "internal_error", "Could not confirm upload.")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{
		"attachment_id": att.ID,
		"status":        att.UploadStatus,
	}})
}

// GetDownloadURL handles GET /api/v1/media/attachments/:attachment_id/download
func (h *Handler) GetDownloadURL(c *gin.Context) {
	attID, err := uuid.Parse(c.Param("attachment_id"))
	if err != nil {
		apiError(c, http.StatusBadRequest, "invalid_request", "Invalid attachment ID.")
		return
	}
	url, err := h.svc.PresignDownload(c.Request.Context(), attID)
	if errors.Is(err, ErrNotFound) {
		apiError(c, http.StatusNotFound, "attachment_not_found", "Attachment not found.")
		return
	}
	if err != nil {
		apiError(c, http.StatusInternalServerError, "internal_error", "Could not generate download URL.")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"download_url": url}})
}

func apiError(c *gin.Context, status int, code, message string) {
	reqID, _ := c.Get("request_id")
	c.JSON(status, gin.H{"error": gin.H{"code": code, "message": message, "request_id": reqID}})
}
