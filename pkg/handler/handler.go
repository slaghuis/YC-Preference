package handler

import (
  "gorm.io/gorm"
  "github.com/slaghuis/YC-Preference/pkg/models"
  "github.com/slaghuis/YC-Preference/pkg/services"
)

type Handler struct {
  db                *gorm.DB
  PreferenceService   services.PreferenceService
  SortOrderService    services.SortOrderService
  LikeService         services.LikeService
}

func NewHandler(database *gorm.DB,
      preferenceSvc services.PreferenceService, 
      sortSvc services.SortOrderService,
      likeSvc services.LikeService) *Handler {
  return &Handler{
    db:                 database,
    PreferenceService:  preferenceSvc,
    SortOrderService:   sortSvc,
    LikeService:        likeSvc,
  }
}

func (h *Handler) Migrate() (err error) {
  h.db.AutoMigrate(
    &models.UserPreference{},
    &models.UserSortOrder{},
    &models.Like{},
  )
  return nil
}
