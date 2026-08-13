package crypto

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/privatemessenger/backend/internal/auth"
)

// Handler serves /api/v1/crypto/...
type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup, authMiddleware gin.HandlerFunc) {
	crypto := rg.Group("/crypto", authMiddleware)
	crypto.PUT("/devices/:device_id/bundle", h.PutBundle)
	crypto.GET("/devices/:device_id/bundle", h.GetBundle)
	crypto.GET("/users/:user_id/devices", h.GetUserBundles)
	crypto.POST("/devices/:device_id/prekeys/replenish", h.ReplenishPrekeys)
}

// PutBundle handles PUT /api/v1/crypto/devices/:device_id/bundle
func (h *Handler) PutBundle(c *gin.Context) {
	actor := auth.MustGetActor(c)
	deviceID, err := uuid.Parse(c.Param("device_id"))
	if err != nil {
		apiError(c, http.StatusBadRequest, "invalid_request", "Invalid device ID.")
		return
	}

	var body struct {
		IdentityKey     string `json:"identity_key"`
		SignedPrekeyID  int    `json:"signed_prekey_id"`
		SignedPrekey    string `json:"signed_prekey"`
		SignedPrekeySig string `json:"signed_prekey_sig"`
		ProtocolVersion int    `json:"protocol_version"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		apiError(c, http.StatusBadRequest, "invalid_request", "Invalid request body.")
		return
	}

	if err := h.svc.PutBundle(c.Request.Context(), deviceID, actor.UserID, KeyBundle{
		IdentityKey:     body.IdentityKey,
		SignedPrekeyID:  body.SignedPrekeyID,
		SignedPrekey:    body.SignedPrekey,
		SignedPrekeySig: body.SignedPrekeySig,
		ProtocolVersion: body.ProtocolVersion,
	}); err != nil {
		apiError(c, http.StatusInternalServerError, "internal_error", "Could not save key bundle.")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"message": "key bundle saved"}})
}

// GetBundle handles GET /api/v1/crypto/devices/:device_id/bundle
func (h *Handler) GetBundle(c *gin.Context) {
	deviceID, err := uuid.Parse(c.Param("device_id"))
	if err != nil {
		apiError(c, http.StatusBadRequest, "invalid_request", "Invalid device ID.")
		return
	}
	bundle, err := h.svc.GetBundle(c.Request.Context(), deviceID)
	if errors.Is(err, ErrNotFound) {
		apiError(c, http.StatusNotFound, "bundle_not_found", "Key bundle not found.")
		return
	}
	if err != nil {
		apiError(c, http.StatusInternalServerError, "internal_error", "Could not fetch key bundle.")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": bundleResponse(bundle)})
}

// GetUserBundles handles GET /api/v1/crypto/users/:user_id/devices
func (h *Handler) GetUserBundles(c *gin.Context) {
	userID, err := uuid.Parse(c.Param("user_id"))
	if err != nil {
		apiError(c, http.StatusBadRequest, "invalid_request", "Invalid user ID.")
		return
	}
	bundles, err := h.svc.GetBundlesForUser(c.Request.Context(), userID)
	if err != nil {
		apiError(c, http.StatusInternalServerError, "internal_error", "Could not fetch key bundles.")
		return
	}
	items := make([]gin.H, len(bundles))
	for i, b := range bundles {
		b := b
		items[i] = bundleResponse(&b)
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

// ReplenishPrekeys handles POST /api/v1/crypto/devices/:device_id/prekeys/replenish
func (h *Handler) ReplenishPrekeys(c *gin.Context) {
	actor := auth.MustGetActor(c)
	deviceID, err := uuid.Parse(c.Param("device_id"))
	if err != nil {
		apiError(c, http.StatusBadRequest, "invalid_request", "Invalid device ID.")
		return
	}
	_ = actor

	var body struct {
		Prekeys []struct {
			KeyID     int    `json:"key_id"`
			PublicKey string `json:"public_key"`
		} `json:"prekeys"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		apiError(c, http.StatusBadRequest, "invalid_request", "Invalid request body.")
		return
	}
	keys := make([]OneTimePrekey, len(body.Prekeys))
	for i, k := range body.Prekeys {
		keys[i] = OneTimePrekey{KeyID: k.KeyID, PublicKey: k.PublicKey}
	}
	if err := h.svc.ReplenishPrekeys(c.Request.Context(), deviceID, keys); err != nil {
		apiError(c, http.StatusInternalServerError, "internal_error", "Could not upload prekeys.")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"count": len(keys)}})
}

func bundleResponse(b *KeyBundle) gin.H {
	return gin.H{
		"device_id":         b.DeviceID,
		"user_id":           b.UserID,
		"identity_key":      b.IdentityKey,
		"signed_prekey_id":  b.SignedPrekeyID,
		"signed_prekey":     b.SignedPrekey,
		"signed_prekey_sig": b.SignedPrekeySig,
		"protocol_version":  b.ProtocolVersion,
		"one_time_prekeys":  b.OneTimePrekeys,
	}
}

func apiError(c *gin.Context, status int, code, message string) {
	reqID, _ := c.Get("request_id")
	c.JSON(status, gin.H{"error": gin.H{"code": code, "message": message, "request_id": reqID}})
}
