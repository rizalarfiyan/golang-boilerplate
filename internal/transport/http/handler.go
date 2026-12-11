package http

import (
	"context"
	"time"

	"github.com/google/uuid"
	types "github.com/oapi-codegen/runtime/types"
	api "github.com/rizalarfiyan/golang-boilerplate/internal/generated/api"
	auth "github.com/rizalarfiyan/golang-boilerplate/internal/modules/auth/usecase"
	"github.com/rizalarfiyan/golang-boilerplate/internal/modules/user/domain"
	user "github.com/rizalarfiyan/golang-boilerplate/internal/modules/user/usecase"
	token "github.com/rizalarfiyan/golang-boilerplate/internal/platform/security/jwt"
	"github.com/rizalarfiyan/golang-boilerplate/internal/shared/apperror"
	"github.com/rizalarfiyan/golang-boilerplate/internal/shared/pagination"
)

type identityKey struct{}
type identity struct {
	actor     domain.Actor
	sessionID string
}
type HealthChecker interface{ HealthCheck(context.Context) error }
type Handler struct {
	users  *user.Service
	auth   *auth.Service
	health HealthChecker
}

func NewHandler(users *user.Service, auth *auth.Service, health HealthChecker) *Handler {
	return &Handler{users, auth, health}
}

var _ api.StrictServerInterface = (*Handler)(nil)

func principal(ctx context.Context) identity {
	value, _ := ctx.Value(identityKey{}).(identity)
	return value
}
func publicUser(u domain.User) api.User {
	return api.User{Id: uuid.MustParse(u.ID), Name: u.Name, Email: types.Email(u.Email), Role: api.UserRole(u.Role), CreatedAt: u.CreatedAt, UpdatedAt: u.UpdatedAt}
}
func userResponse(u domain.User) api.UserResponse {
	return api.UserResponse{Success: true, Message: "Success", Data: publicUser(u)}
}
func tokensResponse(pair token.Pair) api.TokenResponse {
	return api.TokenResponse{Success: true, Message: "Success", Data: api.Tokens{AccessToken: pair.AccessToken, RefreshToken: pair.RefreshToken, TokenType: api.Bearer, ExpiresIn: int(pair.ExpiresIn)}}
}
func (h *Handler) Register(ctx context.Context, request api.RegisterRequestObject) (api.RegisterResponseObject, error) {
	u, err := h.auth.Register(ctx, user.CreateInput{Name: request.Body.Name, Email: request.Body.Email, Password: request.Body.Password})
	if err != nil {
		return nil, err
	}
	return api.Register201JSONResponse(userResponse(u)), nil
}
func (h *Handler) Login(ctx context.Context, request api.LoginRequestObject) (api.LoginResponseObject, error) {
	pair, err := h.auth.Login(ctx, request.Body.Email, request.Body.Password)
	if err != nil {
		return nil, err
	}
	return api.Login200JSONResponse(tokensResponse(pair)), nil
}
func (h *Handler) Refresh(ctx context.Context, request api.RefreshRequestObject) (api.RefreshResponseObject, error) {
	pair, err := h.auth.Refresh(ctx, request.Body.RefreshToken)
	if err != nil {
		return nil, err
	}
	return api.Refresh200JSONResponse(tokensResponse(pair)), nil
}
func (h *Handler) Logout(ctx context.Context, _ api.LogoutRequestObject) (api.LogoutResponseObject, error) {
	p := principal(ctx)
	if err := h.auth.Logout(ctx, p.actor.ID, p.sessionID); err != nil {
		return nil, err
	}
	return api.Logout204Response{}, nil
}
func (h *Handler) Me(ctx context.Context, _ api.MeRequestObject) (api.MeResponseObject, error) {
	u, err := h.users.Account(ctx, principal(ctx).actor.ID)
	if err != nil {
		return nil, err
	}
	return api.Me200JSONResponse(userResponse(u)), nil
}
func (h *Handler) CreateUser(ctx context.Context, request api.CreateUserRequestObject) (api.CreateUserResponseObject, error) {
	if principal(ctx).actor.Role != "admin" {
		return nil, apperror.AccessDenied()
	}
	u, err := h.users.Create(ctx, user.CreateInput{Name: request.Body.Name, Email: request.Body.Email, Password: request.Body.Password}, "user")
	if err != nil {
		return nil, err
	}
	return api.CreateUser201JSONResponse(userResponse(u)), nil
}
func (h *Handler) GetUser(ctx context.Context, request api.GetUserRequestObject) (api.GetUserResponseObject, error) {
	u, err := h.users.Get(ctx, principal(ctx).actor, request.Id.String())
	if err != nil {
		return nil, err
	}
	return api.GetUser200JSONResponse(userResponse(u)), nil
}
func (h *Handler) UpdateUser(ctx context.Context, request api.UpdateUserRequestObject) (api.UpdateUserResponseObject, error) {
	u, err := h.users.Update(ctx, principal(ctx).actor, request.Id.String(), request.Body.Name)
	if err != nil {
		return nil, err
	}
	return api.UpdateUser200JSONResponse(userResponse(u)), nil
}
func (h *Handler) DeleteUser(ctx context.Context, request api.DeleteUserRequestObject) (api.DeleteUserResponseObject, error) {
	if err := h.users.Delete(ctx, principal(ctx).actor, request.Id.String()); err != nil {
		return nil, err
	}
	return api.DeleteUser204Response{}, nil
}
func (h *Handler) ListUsers(ctx context.Context, request api.ListUsersRequestObject) (api.ListUsersResponseObject, error) {
	q := pagination.Query{Page: 1, Limit: 10, SortBy: "created_at", SortOrder: "desc"}
	p := request.Params
	if p.Page != nil {
		q.Page = *p.Page
	}
	if p.Limit != nil {
		q.Limit = *p.Limit
	}
	if p.Search != nil {
		q.Search = *p.Search
	}
	if p.Role != nil {
		q.Role = string(*p.Role)
	}
	if p.SortBy != nil {
		q.SortBy = string(*p.SortBy)
	}
	if p.SortOrder != nil {
		q.SortOrder = string(*p.SortOrder)
	}
	users, meta, err := h.users.List(ctx, principal(ctx).actor, q)
	if err != nil {
		return nil, err
	}
	data := make([]api.User, 0, len(users))
	for _, u := range users {
		data = append(data, publicUser(u))
	}
	return api.ListUsers200JSONResponse{Success: true, Message: "Success", Data: data, Meta: api.Pagination{Page: meta.Page, Limit: meta.Limit, Total: meta.Total, TotalPages: meta.TotalPages}}, nil
}
func (h *Handler) Live(context.Context, api.LiveRequestObject) (api.LiveResponseObject, error) {
	return api.Live200JSONResponse{Status: "alive"}, nil
}
func (h *Handler) Ready(ctx context.Context, _ api.ReadyRequestObject) (api.ReadyResponseObject, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if err := h.health.HealthCheck(ctx); err != nil {
		return nil, apperror.New(apperror.Unavailable, "NOT_READY", "Application not ready")
	}
	return api.Ready200JSONResponse{Status: "ready"}, nil
}
