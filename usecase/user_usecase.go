package usecase

import (
	"os"
	"time"
	"udemy-golang-echo/model"
	"udemy-golang-echo/repository"
	"udemy-golang-echo/validator"

	"github.com/golang-jwt/jwt/v4"
	"golang.org/x/crypto/bcrypt"
)

type IUserUsecase interface {
	SignUp(user model.User) (model.UserResponse, error)
	Login(user model.User) (string, error)
}

// NOTE: このファイル内のコードが依存する interface を定義する。
type userUsecase struct {
	ur repository.IUserRepository
	uv validator.IUserValidator
}

// NOTE: contructor の定義。外部でインスタンス化されたものを受け取る。
func NewUserUsecase(ur repository.IUserRepository, uv validator.IUserValidator) IUserUsecase {
	// NOTE: userUsecase 構造体の実体を作成し、pointer を返している。
	//   返り値は IUserUsecase で、これを満たす全てのメソッドを実装する必要がある。
	return &userUsecase{ur, uv}
}

// NOTE: userUsecase　をポインターレシーバとして、SingUp メソッドを実装する。
func (uu *userUsecase) SignUp(user model.User) (model.UserResponse, error) {
	if err := uu.uv.UserValidate(user); err != nil {
		return model.UserResponse{}, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(user.Password), 10)
	if err != nil {
		return model.UserResponse{}, err
	}
	newUser := model.User{Email: user.Email, Password: string(hash)}
	if err := uu.ur.CreateUser(&newUser); err != nil {
		return model.UserResponse{}, err
	}
	resUser := model.UserResponse{
		ID:    newUser.ID,
		Email: newUser.Email,
	}
	return resUser, nil
}

func (uu *userUsecase) Login(user model.User) (string, error) {
	if err := uu.uv.UserValidate(user); err != nil {
		return "", err
	}
	storedUser := model.User{}
	// NOTE: storedUser に検索したユーザー情報を格納する（戻り値ではなく）。これは、gorm の仕様に沿った実装だと思われる。
	if err := uu.ur.GetUserByEmail(&storedUser, user.Email); err != nil {
		return "", err
	}
	err := bcrypt.CompareHashAndPassword([]byte(storedUser.Password), []byte(user.Password))
	if err != nil {
		return "", err
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": storedUser.ID,
		"exp":     time.Now().Add(time.Hour * 12).Unix(),
	})
	tokenString, err := token.SignedString([]byte(os.Getenv("SECRET")))
	if err != nil {
		return "", err
	}
	return tokenString, nil
}
