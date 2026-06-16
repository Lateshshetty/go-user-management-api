package handler

import (
	"errors"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"

	"go-user-management-api/internal/models"
	"go-user-management-api/internal/service"
)

type UserHandler struct {
	service  *service.UserService
	validate *validator.Validate
	log      *zap.Logger
}

func NewUserHandler(service *service.UserService, log *zap.Logger) *UserHandler {
	return &UserHandler{
		service:  service,
		validate: validator.New(),
		log:      log,
	}
}

func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	var req models.CreateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return badRequest(c, "invalid JSON body")
	}
	if err := h.validate.Struct(req); err != nil {
		return badRequest(c, err.Error())
	}

	user, err := h.service.Create(c.UserContext(), req)
	if err != nil {
		return badRequest(c, err.Error())
	}

	h.log.Info("user created", zap.Int32("user_id", user.ID))
	return c.Status(fiber.StatusCreated).JSON(user)
}

func (h *UserHandler) ListUsers(c *fiber.Ctx) error {
	limit := queryInt(c, "limit", 10)
	offset := queryInt(c, "offset", 0)

	if limit < 1 || limit > 100 {
		return badRequest(c, "limit must be between 1 and 100")
	}
	if offset < 0 {
		return badRequest(c, "offset cannot be negative")
	}

	users, err := h.service.List(c.UserContext(), int32(limit), int32(offset))
	if err != nil {
		h.log.Error("failed to list users", zap.Error(err))
		return serverError(c)
	}

	return c.JSON(fiber.Map{
		"limit":  limit,
		"offset": offset,
		"data":   users,
	})
}

func (h *UserHandler) GetUser(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return badRequest(c, "invalid user id")
	}

	user, err := h.service.GetByID(c.UserContext(), id)
	if errors.Is(err, service.ErrNotFound) {
		return c.Status(fiber.StatusNotFound).JSON(models.ErrorResponse{Error: err.Error()})
	}
	if err != nil {
		h.log.Error("failed to get user", zap.Error(err))
		return serverError(c)
	}

	return c.JSON(user)
}

func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return badRequest(c, "invalid user id")
	}

	var req models.UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return badRequest(c, "invalid JSON body")
	}
	if err := h.validate.Struct(req); err != nil {
		return badRequest(c, err.Error())
	}

	user, err := h.service.Update(c.UserContext(), id, req)
	if errors.Is(err, service.ErrNotFound) {
		return c.Status(fiber.StatusNotFound).JSON(models.ErrorResponse{Error: err.Error()})
	}
	if err != nil {
		return badRequest(c, err.Error())
	}

	h.log.Info("user updated", zap.Int32("user_id", user.ID))
	return c.JSON(user)
}

func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return badRequest(c, "invalid user id")
	}

	err = h.service.Delete(c.UserContext(), id)
	if errors.Is(err, service.ErrNotFound) {
		return c.Status(fiber.StatusNotFound).JSON(models.ErrorResponse{Error: err.Error()})
	}
	if err != nil {
		h.log.Error("failed to delete user", zap.Error(err))
		return serverError(c)
	}

	h.log.Info("user deleted", zap.Int32("user_id", id))
	return c.SendStatus(fiber.StatusNoContent)
}

func parseID(c *fiber.Ctx) (int32, error) {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil || id <= 0 {
		return 0, errors.New("invalid id")
	}
	return int32(id), nil
}

func queryInt(c *fiber.Ctx, key string, fallback int) int {
	value, err := strconv.Atoi(c.Query(key))
	if err != nil {
		return fallback
	}
	return value
}

func badRequest(c *fiber.Ctx, message string) error {
	return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{Error: message})
}

func serverError(c *fiber.Ctx) error {
	return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{Error: "internal server error"})
}
