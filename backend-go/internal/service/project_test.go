package service

import (
	"context"
	"errors"
	"testing"

	"github.com/rose-ja/ai-code-review/backend-go/internal/model"
)

type fakeProjectRepo struct {
	items []model.Project
	err   error
}

func (f *fakeProjectRepo) List(ctx context.Context) ([]model.Project, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.items, nil
}

func TestProjectServiceList(t *testing.T) {
	repo := &fakeProjectRepo{items: []model.Project{
		{ID: "1", Name: "a", Status: "active"},
		{ID: "2", Name: "b", Status: "archived"},
	}}

	svc := NewProjectService(repo)

	got, err := svc.List(context.Background(), "active")
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(got) != 1 || got[0].ID != "1" {
		t.Fatalf("got %+v, want only id=1", got)
	}

	if _, err := svc.List(context.Background(), "bad"); !errors.Is(err, ErrInvalidStatus) {
		t.Fatalf("err = %v, want ErrInvalidStatus", err)
	}
}
