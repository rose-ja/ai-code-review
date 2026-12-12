package repository

import (
	"context"

	"github.com/rose-ja/ai-code-review/backend-go/internal/model"
)

type ProjectRepository interface {
	List(ctx context.Context) ([]model.Project, error)
}

type MemoryProjectRepository struct {
	items []model.Project
}

func NewMemoryProjectRepository() *MemoryProjectRepository {
	return &MemoryProjectRepository{items: []model.Project{
		{ID: "p-001", Name: "demo-project", Status: "active"},
		{ID: "p-002", Name: "archived-project", Status: "archived"},
		{ID: "p-003", Name: "ai-review", Status: "active"},
	}}
}

func (r *MemoryProjectRepository) List(ctx context.Context) ([]model.Project, error) {
	if err := ctx.Err(); err != nil {
        return nil, err
    }
	out := make([]model.Project, len(r.items))
    copy(out, r.items)
    return out, nil
}
