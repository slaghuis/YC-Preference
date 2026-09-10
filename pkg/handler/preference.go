package handler

import (
  "net/http"
  "github.com/gin-gonic/gin"
	"github.com/slaghuis/YC-Preference/pkg/dto"
)

func (h *Handler) AddOrUpdateFilters(c *gin.Context) {
    userId := c.GetString("user_id")
    var prefs dto.Preferences
    if err := c.ShouldBindJSON(&prefs); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    pref, err := h.PreferenceService.AddOrUpdateFilters(c.Request.Context(), userId, prefs)
    if err != nil {
      c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
      return
    }
    c.JSON(http.StatusCreated, pref)
}

func (h *Handler) GetFilters(c *gin.Context) {
    userId := c.GetString("user_id")

    pref, err := h.PreferenceService.GetUserPreference(c.Request.Context(), userId)
    if err != nil {
      c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
      return
    }

    c.JSON(http.StatusOK, pref)
}

func (h *Handler) DeleteFilter(c *gin.Context) {
  userId := c.GetString("user_id")
  filterType := c.Param("filterType")

  err := h.PreferenceService.DeleteFilter(c.Request.Context(), userId, filterType)
  if err != nil {
    c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
    return
  }
  // Load preferences, remove filterType from JSON, save back
    // (implementation detail: unmarshal, filter out, marshal again)

    c.JSON(http.StatusNoContent, nil)
}

func (h *Handler) ClearFilters(c *gin.Context) {
  userId := c.GetString("user_id")

  err := h.PreferenceService.ClearUserPreference(c.Request.Context(), userId)
  if err != nil {
    c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
    return
  }

  c.JSON(http.StatusNoContent, nil)
}
