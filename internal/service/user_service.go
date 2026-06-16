package service

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"go-user-management-api/db/sqlc"
	"go-user-management-api/internal/models"
	"go-user-management-api/internal/repository"
)

const dateLayout = "2006-01-02"

var ErrNotFound = errors.New("user not found")

type UserService struct {
	repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) Create(ctx context.Context, req models.CreateUserRequest) (models.UserResponse, error) {
	name := strings.TrimSpace(req.Name)
	if len(name) < 2 {
		return models.UserResponse{}, errors.New("name must be at least 2 characters")
	}

	dob, err := parseDOB(req.DOB)
	if err != nil {
		return models.UserResponse{}, err
	}

	user, err := s.repo.Create(ctx, sqlc.CreateUserParams{
		Name: name,
		Dob:  dob,
	})
	if err != nil {
		return models.UserResponse{}, err
	}

	return toUserResponse(user), nil
}

func (s *UserService) GetByID(ctx context.Context, id int32) (models.UserResponse, error) {
	user, err := s.repo.GetByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return models.UserResponse{}, ErrNotFound
	}
	if err != nil {
		return models.UserResponse{}, err
	}

	return toUserResponse(user), nil
}

func (s *UserService) List(ctx context.Context, limit int32, offset int32) ([]models.UserResponse, error) {
	users, err := s.repo.List(ctx, sqlc.ListUsersParams{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return nil, err
	}

	response := make([]models.UserResponse, 0, len(users))
	for _, user := range users {
		response = append(response, toUserResponse(user))
	}

	return response, nil
}

func (s *UserService) Update(ctx context.Context, id int32, req models.UpdateUserRequest) (models.UserResponse, error) {
	name := strings.TrimSpace(req.Name)
	if len(name) < 2 {
		return models.UserResponse{}, errors.New("name must be at least 2 characters")
	}

	dob, err := parseDOB(req.DOB)
	if err != nil {
		return models.UserResponse{}, err
	}

	user, err := s.repo.Update(ctx, sqlc.UpdateUserParams{
		ID:   id,
		Name: name,
		Dob:  dob,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return models.UserResponse{}, ErrNotFound
	}
	if err != nil {
		return models.UserResponse{}, err
	}

	return toUserResponse(user), nil
}

func (s *UserService) Delete(ctx context.Context, id int32) error {
	_, err := s.GetByID(ctx, id)
	if err != nil {
		return err
	}

	return s.repo.Delete(ctx, id)
}

func parseDOB(value string) (time.Time, error) {
	dob, err := time.Parse(dateLayout, value)
	if err != nil {
		return time.Time{}, errors.New("dob must use YYYY-MM-DD format")
	}
	if dob.After(time.Now()) {
		return time.Time{}, errors.New("dob cannot be in the future")
	}
	return dob, nil
}

func toUserResponse(user sqlc.User) models.UserResponse {
	return models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  user.Dob.Format(dateLayout),
		Age:  CalculateAge(user.Dob, time.Now()),
	}
}
