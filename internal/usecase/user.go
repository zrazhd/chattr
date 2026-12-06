package usecase

import "chattr/internal/domain"

type UserUsecase struct {
	repo domain.UserRepo
}

func NewUserUsecase(repo domain.UserRepo) *UserUsecase {
	return &UserUsecase{repo: repo}
}
