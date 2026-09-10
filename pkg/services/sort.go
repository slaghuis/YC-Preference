package services

import (
    "context"
    "errors"
    "gorm.io/gorm"

    "github.com/slaghuis/YC-Preference/pkg/dto"
    "github.com/slaghuis/YC-Preference/pkg/models"
    "github.com/slaghuis/YC-Preference/pkg/repositories"
)

type sortOrderService struct {
    repo           *repositories.SortOrderRepository
}

func NewSortOrderService(repo *repositories.SortOrderRepository) SortOrderService {
    return &sortOrderService{
      repo: repo,
    }
}

func (s *sortOrderService) AddOrUpdateSortOrder(ctx context.Context, userId string, order dto.SortOrder) (*models.UserSortOrder, error) {
    // Fetch current preferences to get the record ID.  If not found, create a blank
    item, err := s.repo.GetSortOrder(userId)
    if err != nil {
      item = &models.UserSortOrder{
              UserID:  userId,
              SortOrder: order.SortOrder,
          }
    } else {
      item.SortOrder = order.SortOrder
    }

    if err := s.repo.SaveSortOrder(item); err != nil {
        return nil, err
    }

    return item, nil
  }

  func (s *sortOrderService) GetUserSortOrder(ctx context.Context, userId string) (*dto.SortOrder, error) {

    order, err := s.repo.GetSortOrder(userId)
    if err != nil {
      // Special case: no preferences yet
      if errors.Is(err, gorm.ErrRecordNotFound) {
        // Return an empty DTO instead of error
        return &dto.SortOrder{}, nil
      }
      return nil, err
    }

    result := dto.SortOrder{
      SortOrder : order.SortOrder,
    }

    return &result, nil
  }
