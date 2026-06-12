package service

import (
	"api-nav/internal/dal/repository"
	"api-nav/pkg/jwt"
	"api-nav/pkg/log"
)

type Service struct {
	Logger     *log.Logger
	Jwt        *jwt.JWT
	Repository *repository.Repository
}

func NewService(
	logger *log.Logger,
	jwt *jwt.JWT,
	repository *repository.Repository,
) *Service {
	return &Service{
		Logger:     logger,
		Jwt:        jwt,
		Repository: repository,
	}
}
