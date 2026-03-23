package repository

import (
	"context"
	"errors"
	"strings"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) repositories.UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, u *entities.User) error {
	if u == nil {
		return errors.New("nil user")
	}
	return r.db.WithContext(ctx).Create(u).Error
}

func (r *UserRepository) Count(ctx context.Context) (int64, error) {
	var total int64
	if err := r.db.WithContext(ctx).Model(&entities.User{}).Count(&total).Error; err != nil {
		return 0, err
	}
	return total, nil
}

func (r *UserRepository) List(ctx context.Context, limit int, keyword string) ([]entities.User, error) {
	if limit <= 0 {
		limit = 100
	}
	q := r.db.WithContext(ctx).Order("created_at asc").Limit(limit)
	if v := strings.TrimSpace(keyword); v != "" {
		like := "%" + v + "%"
		q = q.Where("email like ? OR nickname like ? OR role like ?", like, like, like)
	}
	var users []entities.User
	if err := q.Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}

func (r *UserRepository) GetByID(ctx context.Context, id string) (*entities.User, error) {
	if id == "" {
		return nil, nil
	}
	var u entities.User
	err := r.db.WithContext(ctx).First(&u, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*entities.User, error) {
	if email == "" {
		return nil, nil
	}
	var u entities.User
	err := r.db.WithContext(ctx).First(&u, "email = ?", email).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) GetByOIDCSubject(ctx context.Context, subject string) (*entities.User, error) {
	if subject == "" {
		return nil, nil
	}
	var u entities.User
	err := r.db.WithContext(ctx).First(&u, "oidc_subject = ?", subject).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) Update(ctx context.Context, u *entities.User) error {
	if u == nil {
		return errors.New("nil user")
	}
	if strings.TrimSpace(u.ID) == "" {
		return errors.New("missing id")
	}
	return r.db.WithContext(ctx).
		Model(&entities.User{}).
		Where("id = ?", u.ID).
		Updates(map[string]any{
			"status":        u.Status,
			"email":         u.Email,
			"nickname":      u.Nickname,
			"role":          u.Role,
			"auth_provider": u.AuthProvider,
			"oidc_subject":  u.OIDCSubject,
			"password_hash": u.PasswordHash,
		}).
		Error
}

func (r *UserRepository) UpdateRole(ctx context.Context, id string, role string) error {
	if id == "" {
		return errors.New("missing id")
	}
	return r.db.WithContext(ctx).
		Model(&entities.User{}).
		Where("id = ?", id).
		Update("role", role).
		Error
}

func (r *UserRepository) UpdateStatus(ctx context.Context, id string, status string) error {
	if id == "" {
		return errors.New("missing id")
	}
	return r.db.WithContext(ctx).
		Model(&entities.User{}).
		Where("id = ?", id).
		Update("status", status).
		Error
}

func (r *UserRepository) UpdatePassword(ctx context.Context, id string, passwordHash string) error {
	if id == "" {
		return errors.New("missing id")
	}
	return r.db.WithContext(ctx).
		Model(&entities.User{}).
		Where("id = ?", id).
		Update("password_hash", passwordHash).
		Error
}
