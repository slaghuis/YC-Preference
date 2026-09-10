package repositories

import (
    "gorm.io/gorm"
//    "github.com/slaghuis/YC-Preference/pkg/dto"
    "github.com/slaghuis/YC-Preference/pkg/models"
)

type LikeRepository struct {
    db *gorm.DB
}

func NewLikeRepository(db *gorm.DB) *LikeRepository {
    return &LikeRepository{db: db}
}


func (r *LikeRepository) ToggleLike(productID uint, accountID string) (bool, error) {
  var item models.Like

  if result := r.db.First(&item).Where("product_id = ?", productID).Where("account_id = ?", accountID); result.Error != nil {
    item.Score=0;
    item.ProductID = productID
    item.AccountID = accountID
  }

  // Do the toggle with some simple math
  item.Score       = 1-item.Score

  err := r.db.Save(&item).Error
  return (item.Score==1), err
}


func (r *LikeRepository) CountLikes(productID string) (int64, error) {
    var totalSum int64
    err := r.db.Table("likes").
        Select("sum(score)").
        Where("product_id = ?", productID).
        Scan(&totalSum).Error
    return totalSum, err
}


func (r *LikeRepository) IsLiked(productID uint, accountID string) (bool, error) {
    var totalSum int64
    err := r.db.Table("likes").
        Select("sum(score)").
        Where("product_id = ? and account_id = ?", productID, accountID).
        Scan(&totalSum).Error
    return (totalSum>0), err
}
