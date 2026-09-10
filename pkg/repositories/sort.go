package repositories

import (
    "gorm.io/gorm"
    "github.com/slaghuis/YC-Preference/pkg/models"
)

type SortOrderRepository struct {
    db *gorm.DB
}

func NewSortOrderRepository(db *gorm.DB) *SortOrderRepository {
    return &SortOrderRepository{db: db}
}

func (r *SortOrderRepository) SaveSortOrder(pref *models.UserSortOrder) error {
  return r.db.Save(pref).Error
}

func (r *SortOrderRepository) GetSortOrder(userId string) (*models.UserSortOrder, error) {
  var sort models.UserSortOrder
  err := r.db.First(&sort, "user_id = ?", userId).Error
  return &sort, err
}

func (r *SortOrderRepository) ClearSortOrder(userId string) error {
  return r.db.Delete(&models.UserSortOrder{}, "user_id = ?", userId).Error
}
