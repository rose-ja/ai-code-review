package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/rose-ja/ai-code-review/backend-go/internal/model"
	"github.com/rose-ja/ai-code-review/backend-go/internal/repository"
)

var ErrInvalidStatus = errors.New("invalid status")

type ProjectService struct {
	repo repository.ProjectRepository
}

func NewProjectService(repo repository.ProjectRepository) *ProjectService {
	return &ProjectService{repo: repo}
}

func (s *ProjectService) List(ctx context.Context, status string) ([]model.Project, error) {
	switch status {
    case "", "active", "archived":
    default:
        return nil, fmt.Errorf("%w: %q", ErrInvalidStatus, status)
    }

	items, err := s.repo.List(ctx)
    if err != nil {
        return nil, err
    }

	if status == "" {
        return items, nil
    }

	filtered := make([]model.Project, 0, len(items))
    for _, item := range items {
        if item.Status == status {
            filtered = append(filtered, item)
        }
    }
    return filtered, nil
}