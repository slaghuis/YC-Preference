package services

import (
    "context"
    "encoding/json"
    "errors"
    "gorm.io/gorm"
    "gorm.io/datatypes"
    "slices"

    "github.com/slaghuis/YC-Preference/pkg/dto"
    "github.com/slaghuis/YC-Preference/pkg/models"
    "github.com/slaghuis/YC-Preference/pkg/repositories"
)

type preferenceService struct {
    repo           *repositories.PreferenceRepository
}

func NewPreferenceService(repo *repositories.PreferenceRepository) PreferenceService {
    return &preferenceService{
      repo: repo,
    }
}


func (s *preferenceService) AddOrUpdateFilters(ctx context.Context, userId string, prefs dto.Preferences) (*models.UserPreference, error) {
  // Marshal the DTO back into JSON for storage
    filtersJSON, err := json.Marshal(prefs)
    if err != nil {
        return nil, err
    }

    // Fetch current preferences to get the record ID.  If not found, create a blank
    pref, err := s.repo.GetPreference(userId)
    if err != nil {
      pref = &models.UserPreference{
              UserID:  userId,
              Filters: datatypes.JSON(filtersJSON),
          }
    } else {
      pref.Filters = datatypes.JSON(filtersJSON)
    }

    if err := s.repo.SavePreference(pref); err != nil {
        return nil, err
    }

    return pref, nil
  }

func (s *preferenceService) DeleteFilter(ctx context.Context, userId, filterType string) error {
  // Load preferences, remove filterType from JSON, save back
  // (implementation detail: unmarshal, filter out, marshal again)
  pref, err := s.repo.GetPreference(userId)
  if err != nil {
    return err
  }

  var preferences dto.Preferences
  if err := json.Unmarshal(pref.Filters, &preferences); err != nil {
    return err
  }

  // Find the index of filterType
	index := slices.IndexFunc(preferences.Filters, func(f dto.Filter) bool {
		return f.FilterType == filterType
	})

  if index == -1 {
    return errors.New("Filter type not found in user preferences")
  }

  // Remove the filter from preferences
  preferences.Filters = slices.Delete(preferences.Filters, index, index+1)

  // Marshal the DTO back into JSON for storage
  filtersJSON, err := json.Marshal(preferences)
  if err != nil {return err }

  editedPref := models.UserPreference{
    UserID:  userId,
    Filters: datatypes.JSON(filtersJSON),
  }

  return s.repo.SavePreference(&editedPref)
}

func (s *preferenceService) GetUserPreference(ctx context.Context, userId string) (*dto.Preferences, error) {

  pref, err := s.repo.GetPreference(userId)
  if err != nil {
    // Special case: no preferences yet
    if errors.Is(err, gorm.ErrRecordNotFound) {
      // Return an empty DTO instead of error
      return &dto.Preferences{}, nil
    }
    return nil, err
  }

  var preferences dto.Preferences
  if err := json.Unmarshal(pref.Filters, &preferences); err != nil {
    return nil, err
  }

  return &preferences, nil
}


func (s *preferenceService) ClearUserPreference(ctx context.Context, userId string) error {
  return s.repo.ClearPreferences(userId)
}
