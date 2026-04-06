package management

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/router-for-me/CLIProxyAPI/v6/internal/sessionmodel"
)

// ListSessionModels returns all active session→model mappings.
// GET /v0/management/session-models
func (h *Handler) ListSessionModels(c *gin.Context) {
	store := sessionmodel.GetGlobalStore()
	mappings := store.List()

	type entry struct {
		SessionID string `json:"session_id"`
		Model     string `json:"model"`
		CreatedAt string `json:"created_at"`
		UpdatedAt string `json:"updated_at"`
	}

	entries := make([]entry, 0, len(mappings))
	for id, m := range mappings {
		entries = append(entries, entry{
			SessionID: id,
			Model:     m.Model,
			CreatedAt: m.CreatedAt.Format("2006-01-02T15:04:05Z"),
			UpdatedAt: m.UpdatedAt.Format("2006-01-02T15:04:05Z"),
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"count":    len(entries),
		"mappings": entries,
	})
}

// GetSessionModel returns the model mapping for a specific session.
// GET /v0/management/session-models/:session_id
func (h *Handler) GetSessionModel(c *gin.Context) {
	sessionID := strings.TrimSpace(c.Param("session_id"))
	if sessionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "session_id is required"})
		return
	}

	// Special path: "current" returns the most recently active session.
	if sessionID == "current" {
		h.getCurrentSessionModel(c)
		return
	}

	store := sessionmodel.GetGlobalStore()
	m, ok := store.GetMapping(sessionID)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "no mapping for session", "session_id": sessionID})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"session_id": sessionID,
		"model":      m.Model,
		"created_at": m.CreatedAt.Format("2006-01-02T15:04:05Z"),
		"updated_at": m.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	})
}

// SetSessionModel creates or updates a session→model mapping.
// PUT /v0/management/session-models/:session_id
// Body: { "model": "bailian/qwen3.5-plus" }
func (h *Handler) SetSessionModel(c *gin.Context) {
	sessionID := strings.TrimSpace(c.Param("session_id"))
	if sessionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "session_id is required"})
		return
	}

	// Special path: "current" resolves to the most recently active session.
	if sessionID == "current" {
		store := sessionmodel.GetGlobalStore()
		lastSeen, _ := store.LastSeen()
		if lastSeen == "" {
			c.JSON(http.StatusNotFound, gin.H{"error": "no active session detected yet"})
			return
		}
		sessionID = lastSeen
	}

	var body struct {
		Model string `json:"model"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || strings.TrimSpace(body.Model) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "request body must contain non-empty 'model' field"})
		return
	}

	store := sessionmodel.GetGlobalStore()
	store.Set(sessionID, strings.TrimSpace(body.Model))

	c.JSON(http.StatusOK, gin.H{
		"status":     "ok",
		"session_id": sessionID,
		"model":      strings.TrimSpace(body.Model),
	})
}

// DeleteSessionModel removes a session→model mapping.
// DELETE /v0/management/session-models/:session_id
func (h *Handler) DeleteSessionModel(c *gin.Context) {
	sessionID := strings.TrimSpace(c.Param("session_id"))
	if sessionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "session_id is required"})
		return
	}

	store := sessionmodel.GetGlobalStore()
	if !store.Delete(sessionID) {
		c.JSON(http.StatusNotFound, gin.H{"error": "no mapping for session", "session_id": sessionID})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok", "session_id": sessionID})
}

// getCurrentSessionModel returns the most recently active session and its model mapping (if any).
func (h *Handler) getCurrentSessionModel(c *gin.Context) {
	store := sessionmodel.GetGlobalStore()
	sessionID, lastSeen := store.LastSeen()
	if sessionID == "" {
		c.JSON(http.StatusNotFound, gin.H{"error": "no active session detected yet"})
		return
	}

	result := gin.H{
		"session_id": sessionID,
		"last_seen":  lastSeen.Format("2006-01-02T15:04:05Z"),
	}

	if m, ok := store.GetMapping(sessionID); ok {
		result["model"] = m.Model
		result["mapped"] = true
	} else {
		result["model"] = nil
		result["mapped"] = false
	}

	c.JSON(http.StatusOK, result)
}
