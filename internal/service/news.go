package service

import (
	"context"
	"telegram-news/internal/model"
)

type NewsRepository interface {
	Latest(ctx context.Context) ([]model.Article, error)
}

type NewsService struct {
	repository NewsRepository
}

func NewNewsService(r NewsRepository) *NewsService {
	return &NewsService{
		repository: r,
	}
}

func (s *NewsService) Latest(ctx context.Context) ([]model.Article, error) {
	return s.repository.Latest(ctx)
}
