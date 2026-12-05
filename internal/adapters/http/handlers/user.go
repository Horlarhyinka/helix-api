package handlers

import (
	"context"
	"errors"
	"helix-api/internal/adapters/http/dtos"
	"helix-api/internal/adapters/http/utils"
	"helix-api/internal/services"
	"net/http"
	"strings"
	"time"

	"github.com/sirupsen/logrus"
)

type UserHandler struct {
	service *services.UserService
	log     *logrus.Entry
}

func NewUserHandler(svc *services.UserService, log *logrus.Entry) *UserHandler {
	return &UserHandler{
		service: svc,
		log:     log,
	}
}

// CreateUser godoc
// @Summary      Register a new User
// @Description  Creates a new User
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "User ID"
// @Success      200  {object}  User
// @Failure      404  {string}  string "User not found"
// @Router       /users/{id} [get]
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var createDto dtos.CreateUserRequest
	// jitter will variables will be used to simulate a jitter to mitigate timing attack on user registration endpoint
	var (
		jitterMin = 150 * time.Millisecond
		jitterMax = 600 * time.Millisecond
	)
	if err := utils.ValidateAndDecodeInto(r, &createDto); err != nil {
		var valErr *utils.ValidationError
		if errors.As(err, &valErr) {
			// return http error
			errRes := dtos.HttpError{
				Status:  dtos.HttpStatusError,
				Code:    dtos.HttpErrorCodeClientError,
				Message: valErr.Message,
				Details: valErr.Details,
			}
			utils.WriteJSONError(w, http.StatusBadRequest, errRes)
			return
		}
		utils.WriteJSONError(w, http.StatusInternalServerError, dtos.HttpError{
			Status: dtos.HttpStatusError,
			Code:   dtos.HttpErrorCodeServerError,
		})
		return
	}
	createDto.Email = trimSpace(strings.ToLower(createDto.Email))
	createDto.FirstName = trimSpace(createDto.FirstName)
	createDto.LastName = trimSpace(createDto.LastName)
	ctx := context.Background()
	_, err := h.service.CreateUser(ctx, services.CreateUserRequest{
		Email:     createDto.Email,
		FirstName: createDto.FirstName,
		LastName:  createDto.LastName,
		Password:  createDto.Password,
	})
	if err != nil {
		if errors.Is(err, services.ErrEmailAndPasswordRequired) {
			utils.WriteJSONError(w, http.StatusBadRequest, dtos.HttpError{
				Status:  dtos.HttpStatusError,
				Code:    dtos.HttpErrorCodeClientError,
				Message: "email and password are required",
			})
			return
		}
		utils.Jitter(ctx, jitterMin, jitterMax)
		if errors.Is(err, services.ErrUserAlreadyExists) {
			// send ok response to prevent user email enumeration
			utils.WriteJSONResponse(w, http.StatusOK, dtos.HttpResponse{
				Status:     dtos.HttpStatusSuccess,
				StatusCode: http.StatusOK,
				Data:       struct{}{},
			})
			// send login or forget password email
			return
		}
		h.log.WithError(err).Error("failed to create user")
		utils.WriteJSONError(w, http.StatusInternalServerError, dtos.HttpError{
			Status: dtos.HttpStatusError,
			Code: dtos.HttpErrorCodeServerError,
			Message: "internal server error",
		})
		return
	}
	utils.Jitter(ctx, jitterMin, jitterMax)
	utils.WriteJSONResponse(w, http.StatusOK, dtos.HttpResponse{
		Status:     dtos.HttpStatusSuccess,
		StatusCode: http.StatusOK,
		Data:       struct{}{},
	})
	// send verify account email
}

func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) {

}

func (h *UserHandler) ForgetPasswordRequest(w http.ResponseWriter, r *http.Request) {

}

func (h *UserHandler) UpdatePassword(w http.ResponseWriter, r *http.Request) {

}

func trimSpace(s string) string {
	return strings.Trim(s, " ")
}
