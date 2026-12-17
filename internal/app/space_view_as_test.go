package app

import (
	"context"
	"errors"
	"testing"

	"github.com/hamp/booking-sport/internal/domain"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type viewAsSpaceRepo struct {
	spaces  map[primitive.ObjectID]*domain.Space
	created []*domain.Space
}

func newViewAsSpaceRepo() *viewAsSpaceRepo {
	return &viewAsSpaceRepo{spaces: map[primitive.ObjectID]*domain.Space{}}
}

func (r *viewAsSpaceRepo) Create(_ context.Context, space *domain.Space) error {
	if space.ID.IsZero() {
		space.ID = primitive.NewObjectID()
	}
	r.spaces[space.ID] = space
	r.created = append(r.created, space)
	return nil
}

func (r *viewAsSpaceRepo) FindByID(_ context.Context, id primitive.ObjectID) (*domain.Space, error) {
	return r.spaces[id], nil
}

func (r *viewAsSpaceRepo) FindByCenterID(_ context.Context, centerID primitive.ObjectID) ([]domain.Space, error) {
	return nil, nil
}

func (r *viewAsSpaceRepo) FindByCenterAndCategory(_ context.Context, centerID primitive.ObjectID, category domain.SpaceCategory) ([]domain.Space, error) {
	return nil, nil
}

func (r *viewAsSpaceRepo) Update(_ context.Context, space *domain.Space) error {
	r.spaces[space.ID] = space
	return nil
}

func (r *viewAsSpaceRepo) Delete(_ context.Context, id primitive.ObjectID) error {
	delete(r.spaces, id)
	return nil
}

func (r *viewAsSpaceRepo) UpdateScheduleSlot(_ context.Context, id primitive.ObjectID, slot domain.CourtSchedule) error {
	return nil
}

func (r *viewAsSpaceRepo) SyncPartialPaymentSlots(_ context.Context, centerID primitive.ObjectID, partialPaymentEnabled bool) (int64, error) {
	return 0, nil
}

type viewAsCenterRepo struct {
	SportCenterRepository
	centers map[primitive.ObjectID]*domain.SportCenter
}

func (r *viewAsCenterRepo) FindByID(_ context.Context, id primitive.ObjectID) (*domain.SportCenter, error) {
	center := r.centers[id]
	if center == nil {
		return nil, errors.New("center not found")
	}
	return center, nil
}

type viewAsRuleRepo struct {
	ScheduleRuleRepository
}

func (r *viewAsRuleRepo) FindBySpaceID(_ context.Context, spaceID primitive.ObjectID) ([]domain.ScheduleRule, error) {
	return []domain.ScheduleRule{}, nil
}

func TestSpaceUseCaseViewAsCenterScope(t *testing.T) {
	centerA := &domain.SportCenter{ID: primitive.NewObjectID(), Users: []string{"auth0|owner"}}
	centerB := &domain.SportCenter{ID: primitive.NewObjectID(), Users: []string{"auth0|owner"}}
	centers := &viewAsCenterRepo{centers: map[primitive.ObjectID]*domain.SportCenter{
		centerA.ID: centerA,
		centerB.ID: centerB,
	}}
	spaces := newViewAsSpaceRepo()
	spaceB := &domain.Space{
		ID:            primitive.NewObjectID(),
		SportCenterID: centerB.ID,
		Category:      domain.SpaceCategoryCancha,
		Name:          "Cancha B",
		Enabled:       true,
	}
	spaces.spaces[spaceB.ID] = spaceB

	uc := NewSpaceUseCase(spaces, centers)
	ctxA := domain.WithViewAsCenterID(context.Background(), centerA.ID)
	ctxB := domain.WithViewAsCenterID(context.Background(), centerB.ID)

	if err := uc.Create(ctxB, &domain.Space{
		SportCenterID: centerA.ID,
		Category:      domain.SpaceCategoryCancha,
		Name:          "Intrusa",
	}, "auth0|owner"); err == nil {
		t.Fatal("se esperaba error al crear un espacio en otro centro")
	} else {
		var appErr *domain.AppError
		if !errors.As(err, &appErr) || appErr.StatusCode != 403 {
			t.Fatalf("se esperaba AppError 403, got %v", err)
		}
	}

	if err := uc.Create(ctxB, &domain.Space{
		SportCenterID: centerB.ID,
		Category:      domain.SpaceCategoryCancha,
		Name:          "Cancha nueva",
	}, "auth0|owner"); err != nil {
		t.Fatalf("no debía fallar crear en el centro visto: %v", err)
	}

	updated := *spaceB
	updated.Name = "Cancha B editada"
	if err := uc.Update(ctxA, spaceB.ID, &updated, "auth0|owner"); err == nil {
		t.Fatal("se esperaba error al actualizar un espacio de otro centro")
	}
	if err := uc.Update(ctxB, spaceB.ID, &updated, "auth0|owner"); err != nil {
		t.Fatalf("no debía fallar actualizar en el centro visto: %v", err)
	}
	if err := uc.Delete(ctxA, spaceB.ID, "auth0|owner"); err == nil {
		t.Fatal("se esperaba error al eliminar un espacio de otro centro")
	}
	if err := uc.Delete(ctxB, spaceB.ID, "auth0|owner"); err != nil {
		t.Fatalf("no debía fallar eliminar en el centro visto: %v", err)
	}
}

func TestScheduleUseCaseViewAsCenterScope(t *testing.T) {
	centerA := &domain.SportCenter{ID: primitive.NewObjectID(), Users: []string{"auth0|owner"}}
	centerB := &domain.SportCenter{ID: primitive.NewObjectID(), Users: []string{"auth0|owner"}}
	centers := &viewAsCenterRepo{centers: map[primitive.ObjectID]*domain.SportCenter{
		centerA.ID: centerA,
		centerB.ID: centerB,
	}}
	spaces := newViewAsSpaceRepo()
	spaceB := &domain.Space{
		ID:            primitive.NewObjectID(),
		SportCenterID: centerB.ID,
		Category:      domain.SpaceCategoryCancha,
		Name:          "Cancha B",
	}
	spaces.spaces[spaceB.ID] = spaceB

	uc := NewScheduleUseCase(&viewAsRuleRepo{}, nil, nil, spaces, centers)
	ctxA := domain.WithViewAsCenterID(context.Background(), centerA.ID)
	ctxB := domain.WithViewAsCenterID(context.Background(), centerB.ID)

	if _, _, err := uc.GetScheduleConfig(ctxA, spaceB.ID, "auth0|owner"); err == nil {
		t.Fatal("se esperaba error al leer horarios de un espacio de otro centro")
	} else {
		var appErr *domain.AppError
		if !errors.As(err, &appErr) || appErr.StatusCode != 403 {
			t.Fatalf("se esperaba AppError 403, got %v", err)
		}
	}
	if _, _, err := uc.GetScheduleConfig(ctxB, spaceB.ID, "auth0|owner"); err != nil {
		t.Fatalf("no debía fallar leer horarios del centro visto: %v", err)
	}
}
