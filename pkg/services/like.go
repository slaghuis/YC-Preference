package services

import (
    "context"
    "github.com/slaghuis/YC-Preference/pkg/repositories"
)


type likeService struct {
    repo           *repositories.LikeRepository
}

func NewLikeService(repo *repositories.LikeRepository) LikeService {
    return &likeService{
      repo: repo,
    }
}


func (s *likeService) ToggleLike(ctx context.Context, pid, accountID string) (bool, error) {
  productID, err := StrToUint(pid)
  if err != nil {
    return false, err
  }

  return s.repo.ToggleLike(productID, accountID)
}

func (s *likeService) IsLiked(ctx context.Context, pid, accountID string) (bool, error) {
  productID, err := StrToUint(pid)
  if err != nil {
    return false, err
  }

  return s.repo.IsLiked(productID, accountID)
}

func (s *likeService) CountLikes(ctx context.Context, productID string) (int64, error) {
  return s.repo.CountLikes(productID)
}
