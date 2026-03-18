package auth

import (
	"context"
	"testing"

	"cloudpsi-backend/internal/domain/entities"
)

type fakeUserRepo struct {
	byID    map[string]*entities.User
	byEmail map[string]*entities.User
}

func newFakeUserRepo() *fakeUserRepo {
	return &fakeUserRepo{
		byID:    map[string]*entities.User{},
		byEmail: map[string]*entities.User{},
	}
}

func (r *fakeUserRepo) Create(_ context.Context, u *entities.User) error {
	r.byID[u.ID] = u
	r.byEmail[u.Email] = u
	return nil
}

func (r *fakeUserRepo) Count(_ context.Context) (int64, error) {
	return int64(len(r.byID)), nil
}

func (r *fakeUserRepo) List(_ context.Context, _ int, _ string) ([]entities.User, error) {
	items := make([]entities.User, 0, len(r.byID))
	for _, user := range r.byID {
		items = append(items, *user)
	}
	return items, nil
}

func (r *fakeUserRepo) GetByID(_ context.Context, id string) (*entities.User, error) {
	return r.byID[id], nil
}

func (r *fakeUserRepo) GetByEmail(_ context.Context, email string) (*entities.User, error) {
	return r.byEmail[email], nil
}

func (r *fakeUserRepo) UpdatePassword(_ context.Context, id string, passwordHash string) error {
	if user := r.byID[id]; user != nil {
		user.PasswordHash = passwordHash
	}
	return nil
}

func (r *fakeUserRepo) UpdateRole(_ context.Context, id string, role string) error {
	if user := r.byID[id]; user != nil {
		user.Role = role
	}
	return nil
}

func TestRegisterAssignsOwnerThenWarehouseClerk(t *testing.T) {
	t.Parallel()

	repo := newFakeUserRepo()
	service := NewService(repo)

	first, err := service.Register(context.Background(), RegisterParams{
		Email:    "owner@example.com",
		Password: "password123",
		Nickname: "owner",
	})
	if err != nil {
		t.Fatalf("register first user: %v", err)
	}
	if first.User.Role != roleOwner {
		t.Fatalf("expected first user role %q, got %q", roleOwner, first.User.Role)
	}

	second, err := service.Register(context.Background(), RegisterParams{
		Email:    "clerk@example.com",
		Password: "password123",
		Nickname: "clerk",
	})
	if err != nil {
		t.Fatalf("register second user: %v", err)
	}
	if second.User.Role != roleWarehouseClerk {
		t.Fatalf("expected second user role %q, got %q", roleWarehouseClerk, second.User.Role)
	}
}
