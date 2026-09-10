package services

import (
    "context"

    "github.com/slaghuis/YC-Preference/pkg/dto"
    "github.com/slaghuis/YC-Preference/pkg/models"
)


type PreferenceService interface {
  AddOrUpdateFilters(ctx context.Context, userId string, prefs dto.Preferences) (*models.UserPreference, error)
  DeleteFilter(ctx context.Context, userId, filterType string) error
  GetUserPreference(ctx context.Context, userId string) (*dto.Preferences, error)
  ClearUserPreference(ctx context.Context, userId string) error
}

type SortOrderService interface {
  AddOrUpdateSortOrder(ctx context.Context, userId string, prefs dto.SortOrder) (*models.UserSortOrder, error)
  GetUserSortOrder(ctx context.Context, userId string) (*dto.SortOrder, error)
}

type LikeService interface {
  ToggleLike(ctx context.Context, productID, accountID string) (bool, error)
  IsLiked(ctx context.Context, pid, accountID string) (bool, error)
  CountLikes(ctx context.Context, productID string) (int64, error)
}
