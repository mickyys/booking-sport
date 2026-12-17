package app

import (
	"context"
	"testing"

	"github.com/hamp/booking-sport/internal/domain"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type publicSpaceRepo struct {
	viewAsSpaceRepo
	gotCenter   primitive.ObjectID
	gotCategory domain.SpaceCategory
}

func (r *publicSpaceRepo) FindByCenterAndCategory(_ context.Context, centerID primitive.ObjectID, category domain.SpaceCategory) ([]domain.Space, error) {
	r.gotCenter = centerID
	r.gotCategory = category
	return []domain.Space{{Name: "Cancha 1", Category: category}}, nil
}

type publicSlugCenterRepo struct {
	SportCenterRepository
	center *domain.SportCenter
}

func (r *publicSlugCenterRepo) FindBySlug(_ context.Context, slug string) (*domain.SportCenter, error) {
	return r.center, nil
}

func TestListCourtsBySlugFiltersByCenterAndCategory(t *testing.T) {
	centerID := primitive.NewObjectID()
	repo := &publicSpaceRepo{}
	uc := NewSpaceUseCase(repo, &publicSlugCenterRepo{center: &domain.SportCenter{ID: centerID}})

	spaces, err := uc.ListCourtsBySlug(context.Background(), "ipsa")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(spaces) != 1 {
		t.Fatalf("spaces = %d, want 1", len(spaces))
	}
	if repo.gotCenter != centerID {
		t.Errorf("center = %v, want %v", repo.gotCenter, centerID)
	}
	if repo.gotCategory != domain.SpaceCategoryCancha {
		t.Errorf("category = %q, want cancha", repo.gotCategory)
	}
}
