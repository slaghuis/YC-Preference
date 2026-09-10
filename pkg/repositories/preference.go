package repositories

import (
    "gorm.io/gorm"
    "github.com/slaghuis/YC-Preference/pkg/models"
)

type PreferenceRepository struct {
    db *gorm.DB
}

func NewPreferenceRepository(db *gorm.DB) *PreferenceRepository {
    return &PreferenceRepository{db: db}
}


func (r *PreferenceRepository) SavePreference(pref *models.UserPreference) error {
  return r.db.Save(pref).Error
}

func (r *PreferenceRepository) GetPreference(userId string) (*models.UserPreference, error) {
  var pref models.UserPreference
  err := r.db.First(&pref, "user_id = ?", userId).Error
  return &pref, err
}

func (r *PreferenceRepository) ClearPreferences(userId string) error {
  return r.db.Delete(&models.UserPreference{}, "user_id = ?", userId).Error
}
