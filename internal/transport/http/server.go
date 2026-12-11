package http

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"strconv"
	"strings"
	"time"

	"github.com/bytedance/sonic"
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers/gorillamux"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/adaptor"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/helmet"
	"github.com/gofiber/fiber/v3/middleware/limiter"
	fiberlogger "github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	"github.com/google/uuid"
	middleware "github.com/oapi-codegen/fiber-v3-middleware"
	"github.com/rizalarfiyan/golang-boilerplate/internal/config"
	api "github.com/rizalarfiyan/golang-boilerplate/internal/generated/api"
	"github.com/rizalarfiyan/golang-boilerplate/internal/shared/apperror"
	"github.com/rizalarfiyan/golang-boilerplate/internal/transport/http/errorhandler"
	"github.com/rs/zerolog"
)

type structValidator struct{ validator *validator.Validate }

func (v structValidator) Validate(value any) error { return v.validator.Struct(value) }
func NewServer(cfg *config.Config, h *Handler, log zerolog.Logger, root context.Context) (*fiber.App, error) {
	fail := errorhandler.New(log)
	settings := fiber.Config{AppName: cfg.AppName, JSONEncoder: sonic.Marshal, JSONDecoder: sonic.Unmarshal, ErrorHandler: fail, StructValidator: structValidator{validator.New()}, BodyLimit: cfg.BodyLimit, ReadTimeout: cfg.ReadTimeout, WriteTimeout: cfg.WriteTimeout, IdleTimeout: cfg.IdleTimeout, Immutable: true}
	if cfg.TrustedProxies != "" {
		settings.TrustProxy = true
		settings.ProxyHeader = "X-Forwarded-For"
		settings.EnableIPValidation = true
		settings.TrustProxyConfig = fiber.TrustProxyConfig{Proxies: strings.Split(cfg.TrustedProxies, ",")}
	}
	app := fiber.New(settings)
	app.Use(requestid.New())
	app.Use(fiberlogger.New(fiberlogger.Config{Stream: io.Discard, Format: "${latency}", Done: func(c fiber.Ctx, duration []byte) {
		log.Info().Str("request_id", requestid.FromContext(c)).Str("method", c.Method()).Str("path", c.Path()).Int("status", c.Response().StatusCode()).Str("duration", strings.TrimSpace(string(duration))).Msg("HTTP request")
	}}))
	app.Use(recover.New(), helmet.New())
	origins := []string{}
	if cfg.CORSOrigins != "" {
		origins = strings.Split(cfg.CORSOrigins, ",")
	}
	corsSettings := cors.Config{AllowOrigins: origins}
	if len(origins) == 0 {
		corsSettings.AllowOriginsFunc = func(string) bool { return false }
	}
	app.Use(cors.New(corsSettings))
	app.Use(func(c fiber.Ctx) error {
		ctx, cancel := context.WithTimeout(root, cfg.RequestTimeout)
		defer cancel()
		c.SetContext(ctx)
		err := c.Next()
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return err
	})
	for path, max := range map[string]int{"/api/v1/auth/login": cfg.LoginRate, "/api/v1/auth/register": cfg.RegisterRate, "/api/v1/auth/refresh": cfg.RefreshRate} {
		app.Use(path, limiter.New(limiter.Config{Max: max, Expiration: time.Minute, LimitReached: func(c fiber.Ctx) error { return fiber.ErrTooManyRequests }}))
	}
	spec, err := api.GetSwagger()
	if err != nil {
		return nil, err
	}
	spec.Servers = nil
	router, err := gorillamux.NewRouter(spec)
	if err != nil {
		return nil, err
	}
	options := &middleware.Options{MultiErrorHandler: schemaErrors, Options: openapi3filter.Options{MultiError: true, AuthenticationFunc: func(ctx context.Context, input *openapi3filter.AuthenticationInput) error {
		c := middleware.GetFiberContext(ctx)
		scheme, value, ok := strings.Cut(c.Get("Authorization"), " ")
		if !ok || !strings.EqualFold(scheme, "Bearer") {
			c.Locals("authentication_error", apperror.Denied())
			return apperror.Denied()
		}
		actor, claims, err := h.auth.Authenticate(c.Context(), value)
		if err != nil {
			c.Locals("authentication_error", err)
			return err
		}
		c.SetContext(context.WithValue(c.Context(), identityKey{}, identity{actor: actor, sessionID: claims.SessionID}))
		return nil
	}}}
	// This adapter retains the middleware's validated body while translating its errors to the API contract.
	app.Use(func(c fiber.Ctx) error {
		request, convertErr := adaptor.ConvertRequest(c, false)
		if convertErr != nil {
			return fiber.ErrBadRequest
		}
		if _, _, routeErr := router.FindRoute(request); routeErr != nil {
			return fiber.ErrNotFound
		}
		if len(c.Body()) > 0 {
			media, _, err := mime.ParseMediaType(c.Get("Content-Type"))
			if err != nil || media != "application/json" {
				return fiber.ErrUnsupportedMediaType
			}
			if !json.Valid(c.Body()) {
				return apperror.New(apperror.BadRequest, "MALFORMED_JSON", "Malformed JSON")
			}
		}
		if err := middleware.ValidateRequestFromContext(c, router, options); err != nil {
			if authErr, ok := c.Locals("authentication_error").(error); ok {
				return authErr
			}
			if strings.Contains(c.Path(), "/users/") {
				if _, parseErr := parseUserID(c.Path()); parseErr != nil {
					return apperror.New(apperror.BadRequest, "INVALID_PATH", "Invalid user ID")
				}
			}
			var application *apperror.Error
			if errors.As(err, &application) {
				return err
			}
			return apperror.Invalid("request", "Request does not match the API schema")
		}
		return c.Next()
	})
	api.RegisterHandlers(app, api.NewStrictHandler(h, nil))
	return app, nil
}

func parseUserID(path string) (uuid.UUID, error) {
	return uuid.Parse(strings.TrimPrefix(path, "/api/v1/users/"))
}

func schemaErrors(multiple openapi3.MultiError) error {
	details := map[string]string{}
	for _, err := range multiple {
		var requestError *openapi3filter.RequestError
		if errors.As(err, &requestError) {
			if requestError.Parameter != nil {
				details[requestError.Parameter.Name] = "Invalid parameter"
				continue
			}
			var schemaError *openapi3.SchemaError
			if errors.As(err, &schemaError) {
				field := ""
				for _, part := range schemaError.JSONPointer() {
					if _, err := strconv.Atoi(part); err == nil {
						field += fmt.Sprintf("[%s]", part)
					} else {
						if field != "" {
							field += "."
						}
						field += part
					}
				}
				if field == "" {
					field = "body"
				}
				details[field] = "Invalid field value"
				continue
			}
		}
		details["request"] = "Request does not match the API schema"
	}
	return &apperror.Error{Kind: apperror.Validation, Code: "VALIDATION_ERROR", Message: "Validation failed", Details: details}
}
