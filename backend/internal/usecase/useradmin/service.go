package useradmin

import (
	"context"
	"errors"
	"strings"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
)

var allowedRoles = map[string]struct{}{
	"owner":           {},
	"admin":           {},
	"buyer":           {},
	"seller":          {},
	"warehouse_clerk": {},
	"auditor":         {},
}

var allowedStatuses = map[string]struct{}{
	"active":   {},
	"inactive": {},
}

type Service struct {
	users repositories.UserRepository
}

func NewService(users repositories.UserRepository) Contract {
	return &Service{users: users}
}

func (s *Service) ListUsers(ctx context.Context, limit int, keyword string) ([]entities.User, error) {
	if s.users == nil {
		return nil, errors.New("nil users repo")
	}
	return s.users.List(ctx, limit, keyword)
}

func (s *Service) UpdateUserRole(ctx context.Context, actorID, actorRole, targetID, nextRole string) (*entities.User, error) {
	if s.users == nil {
		return nil, errors.New("nil users repo")
	}
	actorID = strings.TrimSpace(actorID)
	actorRole = strings.TrimSpace(actorRole)
	targetID = strings.TrimSpace(targetID)
	nextRole = strings.TrimSpace(nextRole)
	if targetID == "" {
		return nil, errors.New("TARGET_REQUIRED")
	}
	if nextRole == "" {
		return nil, errors.New("ROLE_REQUIRED")
	}
	if _, ok := allowedRoles[nextRole]; !ok {
		return nil, errors.New("INVALID_ROLE")
	}

	target, err := s.users.GetByID(ctx, targetID)
	if err != nil {
		return nil, err
	}
	if target == nil {
		return nil, errors.New("NOT_FOUND")
	}
	if actorID == target.ID && target.Role != nextRole {
		return nil, errors.New("SELF_ROLE_CHANGE_FORBIDDEN")
	}
	if nextRole == "owner" && actorRole != "owner" {
		return nil, errors.New("OWNER_ASSIGNMENT_FORBIDDEN")
	}
	if target.Role == "owner" && nextRole != "owner" {
		users, err := s.users.List(ctx, 1000, "")
		if err != nil {
			return nil, err
		}
		ownerCount := 0
		for _, user := range users {
			if strings.TrimSpace(user.Role) == "owner" {
				ownerCount++
			}
		}
		if ownerCount <= 1 {
			return nil, errors.New("LAST_OWNER")
		}
	}
	if target.Role == nextRole {
		return target, nil
	}
	if err := s.users.UpdateRole(ctx, target.ID, nextRole); err != nil {
		return nil, err
	}
	target.Role = nextRole
	return target, nil
}

func (s *Service) UpdateUserStatus(ctx context.Context, actorID, actorRole, targetID, nextStatus string) (*entities.User, error) {
	if s.users == nil {
		return nil, errors.New("nil users repo")
	}
	actorID = strings.TrimSpace(actorID)
	actorRole = strings.TrimSpace(actorRole)
	targetID = strings.TrimSpace(targetID)
	nextStatus = strings.TrimSpace(nextStatus)
	if targetID == "" {
		return nil, errors.New("TARGET_REQUIRED")
	}
	if nextStatus == "" {
		return nil, errors.New("STATUS_REQUIRED")
	}
	if _, ok := allowedStatuses[nextStatus]; !ok {
		return nil, errors.New("INVALID_STATUS")
	}

	target, err := s.users.GetByID(ctx, targetID)
	if err != nil {
		return nil, err
	}
	if target == nil {
		return nil, errors.New("NOT_FOUND")
	}
	if actorID == target.ID && strings.TrimSpace(target.Status) != nextStatus {
		return nil, errors.New("SELF_STATUS_CHANGE_FORBIDDEN")
	}
	if strings.TrimSpace(target.Role) == "owner" && actorRole != "owner" && strings.TrimSpace(target.Status) != nextStatus {
		return nil, errors.New("OWNER_STATUS_CHANGE_FORBIDDEN")
	}
	if currentStatus(target.Status) == nextStatus {
		target.Status = nextStatus
		return target, nil
	}
	if strings.TrimSpace(target.Role) == "owner" && nextStatus != "active" {
		users, err := s.users.List(ctx, 1000, "")
		if err != nil {
			return nil, err
		}
		activeOwnerCount := 0
		for _, user := range users {
			if strings.TrimSpace(user.Role) == "owner" && currentStatus(user.Status) == "active" {
				activeOwnerCount++
			}
		}
		if activeOwnerCount <= 1 {
			return nil, errors.New("LAST_ACTIVE_OWNER")
		}
	}
	if err := s.users.UpdateStatus(ctx, target.ID, nextStatus); err != nil {
		return nil, err
	}
	target.Status = nextStatus
	return target, nil
}

func currentStatus(status string) string {
	if strings.TrimSpace(status) == "" {
		return "active"
	}
	return strings.TrimSpace(status)
}
