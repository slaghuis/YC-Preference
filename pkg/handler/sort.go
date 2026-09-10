package handler

import (
  "net/http"
  "github.com/gin-gonic/gin"
	"github.com/slaghuis/YC-Preference/pkg/dto"
)

func (h *Handler) AddOrUpdateSort(c *gin.Context) {
    userId := c.GetString("user_id")
    var prefs dto.SortOrder
    if err := c.ShouldBindJSON(&prefs); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    sort, err := h.SortOrderService.AddOrUpdateSortOrder(c.Request.Context(), userId, prefs)
    if err != nil {
      c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
      return
    }
    c.JSON(http.StatusCreated, sort)
}

func (h *Handler) GetSort(c *gin.Context) {
    userId := c.GetString("user_id")

    sort, err := h.SortOrderService.GetUserSortOrder(c.Request.Context(), userId)
    if err != nil {
      c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
      return
    }

    c.JSON(http.StatusOK, sort)
}
