package repository

import (
	"udemy-golang-echo/model"

	"gorm.io/gorm"
)

type IUserRepository interface {
	GetUserByEmail(user *model.User, email string) error
	CreateUser(user *model.User) error
}

type userRepository struct {
	db *gorm.DB
}

// NOTE: 外部でインスタンス化された db を受け取る。
func NewUserRepository(db *gorm.DB) IUserRepository {
// NOTE: userRepository 構造体の実体を作成し、pointer を返している。
	return &userRepository{db}
}

func (ur *userRepository) GetUserByEmail(user *model.User, email string) error {
	// NOTE: 検索対象が見つかったら、引数で受け取った user が指し示すアドレスの中身を書き換える。
	if err := ur.db.Where("email=?", email).First(user).Error; err != nil {
		return err
	}
	return nil
}

func (ur *userRepository) CreateUser(user *model.User) error {
	if err := ur.db.Create(user).Error; err != nil {
		return err
	}
	return nil
}
