package handler

import (
  "net/http"
  "github.com/gin-gonic/gin"
)

func (h *Handler) ToggleLike(c *gin.Context) {
  productID := c.Param("id")  // Product_id in this case
  accountID := c.GetString("user_id")
  like, err := h.LikeService.ToggleLike(c.Request.Context(), productID, accountID)
  if err != nil {
    c.JSON(http.StatusInternalServerError, err)
    return
  }

  c.JSON(http.StatusOK, gin.H{
    "like": like,
    })
}

func (h *Handler) GetLike(c *gin.Context) {
  productID := c.Param("id")
  accountID := c.GetString("user_id")
  liked, err := h.LikeService.IsLiked(c.Request.Context(), productID, accountID)
  if err != nil {
    c.JSON(http.StatusInternalServerError, err)
    return
  }

  c.JSON(http.StatusOK, gin.H{
    "liked": liked,
  })
}

func (h *Handler) CountLikes(c *gin.Context) {
  id := c.Param("id")
  count, err := h.LikeService.CountLikes(c.Request.Context(), id)
  if err != nil {
    c.JSON(http.StatusInternalServerError, err)
    return
  }

  c.JSON(http.StatusOK, gin.H{
    "count": count,
  })
}
