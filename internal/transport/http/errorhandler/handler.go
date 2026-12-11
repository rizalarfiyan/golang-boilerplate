package errorhandler

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	"github.com/google/uuid"
	api "github.com/rizalarfiyan/golang-boilerplate/internal/generated/api"
	"github.com/rizalarfiyan/golang-boilerplate/internal/shared/apperror"
	"github.com/rs/zerolog"
)

var statuses = map[apperror.Kind]int{apperror.BadRequest: 400, apperror.Validation: 422, apperror.Unauthorized: 401, apperror.Forbidden: 403, apperror.NotFound: 404, apperror.Conflict: 409, "PAYLOAD_TOO_LARGE": 413, "UNSUPPORTED_MEDIA_TYPE": 415, "TOO_MANY_REQUESTS": 429, apperror.Internal: 500, apperror.Unavailable: 503, "UPSTREAM": 502, "UPSTREAM_TIMEOUT": 504}

func New(log zerolog.Logger) fiber.ErrorHandler {
	return func(c fiber.Ctx, err error) error {
		status := 500
		code := "INTERNAL_ERROR"
		message := "Internal server error"
		var details map[string]string
		var application *apperror.Error
		var native *fiber.Error
		switch {
		case errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
			status = 503
			code = "UNAVAILABLE"
			message = "Service unavailable"
		case errors.As(err, &application):
			if mapped, ok := statuses[application.Kind]; ok {
				status = mapped
			}
			code = application.Code
			message = application.Message
			details = application.Details
		case errors.As(err, &native):
			status = native.Code
			message = http.StatusText(status)
			code = http.StatusText(status)
		}
		if status >= 500 {
			log.Error().Str("request_id", requestid.FromContext(c)).Str("error_code", code).Str("cause_type", fmt.Sprintf("%T", err)).Msg("Request failed")
		}
		if status == 401 {
			c.Set("WWW-Authenticate", "Bearer")
		}
		var response api.ErrorResponse
		response.Success = false
		response.Message = message
		response.RequestId = requestid.FromContext(c)
		if response.RequestId == "" {
			response.RequestId = uuid.NewString()
			c.Set("X-Request-ID", response.RequestId)
		}
		response.Error.Code = code
		if len(details) > 0 {
			response.Error.Details = &details
		}
		c.Locals("error_code", code)
		return c.Status(status).JSON(response)
	}
}
