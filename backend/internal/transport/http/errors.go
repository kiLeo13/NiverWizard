package http

import (
	"encoding/json"
	"errors"
	"github.com/labstack/echo/v5"
	"log/slog"
	nethttp "net/http"
	"niverwizard/internal/app/auth"
	appevent "niverwizard/internal/app/event"
	"niverwizard/internal/app/location"
	domainevent "niverwizard/internal/domain/event"
	"niverwizard/internal/domain/session"
	"niverwizard/internal/domain/user"
	"niverwizard/internal/richtext"
	"niverwizard/internal/transport/http/httperr"
	"niverwizard/internal/transport/http/i18n"
	"niverwizard/internal/transport/http/validation"
)

const (
	errCodeNotFound       = "NOT_FOUND"
	errCodeInvalidBody    = "INVALID_FORM_BODY"
	errCodeInvalidParam   = "INVALID_PARAMETER"
	errCodeUnauthorized   = "UNAUTHORIZED"
	errCodeForbidden      = "FORBIDDEN"
	errCodeConflict       = "CONFLICT"
	errCodeEventIsDraft   = "EVENT_IS_DRAFT"
	errCodeInternalServer = "INTERNAL_SERVER_ERROR"
)

type apiError struct {
	status  int
	code    string
	message string
	fields  map[string]string
}

type errorHandler struct {
	logger    *slog.Logger
	validator *validation.Validator
	bundle    *i18n.Bundle
}

// newErrorHandler builds an Echo HTTPErrorHandler that maps domain, validation,
// and request-binding errors into localized JSON error envelopes.
func newErrorHandler(logger *slog.Logger, validator *validation.Validator, bundle *i18n.Bundle) echo.HTTPErrorHandler {
	h := &errorHandler{
		logger:    logger,
		validator: validator,
		bundle:    bundle,
	}
	return h.handle
}

// handle writes a localized error response for err if the response has not already
// been committed, logging server-side (5xx) failures with request context.
func (h *errorHandler) handle(c *echo.Context, err error) {
	if resp, _ := echo.UnwrapResponse(c.Response()); resp != nil && resp.Committed {
		return
	}

	lang := c.Request().Header.Get("Accept-Language")
	ae := h.resolve(lang, err)

	if ae.status >= nethttp.StatusInternalServerError {
		h.logger.ErrorContext(c.Request().Context(), "unhandled HTTP error", "error", err)
	}

	_ = writeError(c, ae)
}

// resolve maps a Go error into an HTTP status, machine-readable error code, localized
// message, and optional per-field details without performing I/O or logging.
func (h *errorHandler) resolve(lang string, err error) *apiError {
	if ae, ok := h.validationError(lang, err); ok {
		return ae
	}
	if ae, ok := h.bindTypeError(lang, err); ok {
		return ae
	}
	if ae, ok := h.invalidParamError(lang, err); ok {
		return ae
	}

	switch {
	case errors.Is(err, domainevent.ErrEventIsDraft):
		return &apiError{
			status:  nethttp.StatusConflict,
			code:    errCodeEventIsDraft,
			message: h.bundle.T(lang, "error.event_is_draft"),
		}
	case errors.Is(err, domainevent.ErrSlugRequiresDraft):
		return &apiError{
			status:  nethttp.StatusUnprocessableEntity,
			code:    errCodeInvalidBody,
			message: h.bundle.T(lang, "error.invalid_fields"),
			fields: map[string]string{
				"slug": h.bundle.T(lang, "error.event_slug_requires_draft"),
			},
		}
	case errors.Is(err, domainevent.ErrCannotRedraft):
		return &apiError{
			status:  nethttp.StatusUnprocessableEntity,
			code:    errCodeInvalidBody,
			message: h.bundle.T(lang, "error.invalid_fields"),
			fields: map[string]string{
				"is_draft": h.bundle.T(lang, "error.event_cannot_redraft"),
			},
		}
	case errors.Is(err, domainevent.ErrStartsAtTooSoon):
		return &apiError{
			status:  nethttp.StatusUnprocessableEntity,
			code:    errCodeInvalidBody,
			message: h.bundle.T(lang, "error.invalid_fields"),
			fields: map[string]string{
				"starts_at": h.bundle.T(lang, "error.event_starts_at_locked"),
			},
		}
	case errors.Is(err, domainevent.ErrInvalidUpdate):
		return &apiError{
			status:  nethttp.StatusUnprocessableEntity,
			code:    errCodeInvalidBody,
			message: h.bundle.T(lang, "error.invalid_fields"),
		}
	case errors.Is(err, location.ErrInvalidPostalCode):
		return &apiError{
			status:  nethttp.StatusBadRequest,
			code:    errCodeInvalidBody,
			message: h.bundle.T(lang, "error.invalid_postal_code"),
		}
	case errors.Is(err, user.ErrEmptyUpdate):
		return &apiError{
			status:  nethttp.StatusBadRequest,
			code:    errCodeInvalidBody,
			message: h.bundle.T(lang, "error.empty_update"),
		}
	case errors.Is(err, appevent.ErrEmptyUpdate):
		return &apiError{
			status:  nethttp.StatusBadRequest,
			code:    errCodeInvalidBody,
			message: h.bundle.T(lang, "error.empty_update"),
		}
	case errors.Is(err, location.ErrEmptyPlaceQuery):
		return &apiError{
			status:  nethttp.StatusBadRequest,
			code:    errCodeInvalidBody,
			message: h.bundle.T(lang, "error.empty_place_query"),
		}
	case errors.Is(err, user.ErrInvalidPassword):
		return &apiError{
			status:  nethttp.StatusUnprocessableEntity,
			code:    errCodeInvalidBody,
			message: h.bundle.T(lang, "error.invalid_fields"),
			fields: map[string]string{
				"password": h.bundle.T(lang, "error.invalid_password"),
			},
		}
	case errors.Is(err, richtext.ErrMaxChars):
		return &apiError{
			status:  nethttp.StatusUnprocessableEntity,
			code:    errCodeInvalidBody,
			message: h.bundle.T(lang, "error.invalid_fields"),
			fields: map[string]string{
				"overview": h.bundle.T(lang, "error.overview_too_long"),
			},
		}
	case isAny(err,
		richtext.ErrInvalidRoot,
		richtext.ErrUnsupportedNode,
		richtext.ErrUnsupportedMark,
		richtext.ErrInvalidNode,
		richtext.ErrInvalidAttrs,
		richtext.ErrMaxDepth,
	):
		return &apiError{
			status:  nethttp.StatusUnprocessableEntity,
			code:    errCodeInvalidBody,
			message: h.bundle.T(lang, "error.invalid_fields"),
			fields: map[string]string{
				"overview": h.bundle.T(lang, "error.invalid_overview"),
			},
		}
	case errors.Is(err, appevent.ErrEventsTooClose):
		return &apiError{
			status:  nethttp.StatusConflict,
			code:    errCodeConflict,
			message: h.bundle.T(lang, "error.events_too_close"),
		}
	case isNotFound(err):
		return &apiError{
			status:  nethttp.StatusNotFound,
			code:    errCodeNotFound,
			message: h.bundle.T(lang, "error.not_found"),
		}
	case isConflict(err):
		return &apiError{
			status:  nethttp.StatusConflict,
			code:    errCodeConflict,
			message: h.bundle.T(lang, "error.conflict"),
		}
	case isUnauthorized(err):
		return &apiError{
			status:  nethttp.StatusUnauthorized,
			code:    errCodeUnauthorized,
			message: h.bundle.T(lang, "error.unauthorized"),
		}
	case errors.Is(err, location.ErrLookupUnavailable):
		return &apiError{
			status:  nethttp.StatusBadGateway,
			code:    errCodeInternalServer,
			message: h.bundle.T(lang, "error.postal_code_unavailable"),
		}
	}

	if sc := echo.StatusCode(err); sc >= 400 && sc < 500 {
		return &apiError{status: sc, code: statusToCode(sc), message: nethttp.StatusText(sc)}
	}

	return &apiError{
		status:  nethttp.StatusInternalServerError,
		code:    errCodeInternalServer,
		message: h.bundle.T(lang, "error.unexpected"),
	}
}

// statusToCode translates standard 4xx HTTP status codes from Echo framework errors
// into the API's machine-readable error code constants.
func statusToCode(status int) string {
	switch status {
	case nethttp.StatusNotFound:
		return errCodeNotFound
	case nethttp.StatusUnauthorized:
		return errCodeUnauthorized
	case nethttp.StatusForbidden:
		return errCodeForbidden
	case nethttp.StatusConflict:
		return errCodeConflict
	case nethttp.StatusBadRequest,
		nethttp.StatusUnprocessableEntity:
		return errCodeInvalidBody
	default:
		return "UNKNOWN"
	}
}

// validationError checks whether err contains struct validation failures and converts
// them into a 422 Unprocessable Entity apiError with localized per-field messages.
func (h *errorHandler) validationError(lang string, err error) (*apiError, bool) {
	fields, ok := h.validator.FormatFields(err, lang)
	if !ok {
		return nil, false
	}
	return &apiError{
		status:  nethttp.StatusUnprocessableEntity,
		code:    errCodeInvalidBody,
		message: h.bundle.T(lang, "error.invalid_fields"),
		fields:  fields,
	}, true
}

// bindTypeError checks whether err is a JSON type mismatch during request body decoding
// and converts it into a 400 Bad Request apiError identifying the offending wire field.
func (h *errorHandler) bindTypeError(lang string, err error) (*apiError, bool) {
	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) {
		return &apiError{
			status:  nethttp.StatusBadRequest,
			code:    errCodeInvalidBody,
			message: h.bundle.T(lang, "error.invalid_field_type"),
			fields: map[string]string{
				typeErr.Field: h.bundle.T(lang, "error.expected_type", typeErr.Type.String()),
			},
		}, true
	}

	var syntaxErr *json.SyntaxError
	if errors.As(err, &syntaxErr) {
		return &apiError{
			status:  nethttp.StatusBadRequest,
			code:    errCodeInvalidBody,
			message: h.bundle.T(lang, "error.invalid_json"),
		}, true
	}

	if errors.Is(err, richtext.ErrInvalidRoot) {
		return &apiError{
			status:  nethttp.StatusBadRequest,
			code:    errCodeInvalidBody,
			message: h.bundle.T(lang, "error.invalid_fields"),
			fields: map[string]string{
				"overview": h.bundle.T(lang, "error.invalid_overview"),
			},
		}, true
	}

	var bindErr *echo.BindingError
	if errors.As(err, &bindErr) && bindErr.Field != "" {
		return &apiError{
			status:  nethttp.StatusBadRequest,
			code:    errCodeInvalidParam,
			message: h.bundle.T(lang, "error.invalid_parameter"),
			fields: map[string]string{
				bindErr.Field: h.bundle.T(lang, "error.invalid_field_type"),
			},
		}, true
	}
	return nil, false
}

func (h *errorHandler) invalidParamError(lang string, err error) (*apiError, bool) {
	var paramErr *httperr.InvalidParamError
	if !errors.As(err, &paramErr) {
		return nil, false
	}

	expected := h.bundle.T(lang, "type."+string(paramErr.Expected))
	return &apiError{
		status:  nethttp.StatusBadRequest,
		code:    errCodeInvalidParam,
		message: h.bundle.T(lang, "error.invalid_parameter"),
		fields: map[string]string{
			paramErr.Param: h.bundle.T(lang, "error.expected_type", expected),
		},
	}, true
}

// isAny reports whether err matches any of the target sentinel errors via errors.Is.
func isAny(err error, targets ...error) bool {
	for _, target := range targets {
		if errors.Is(err, target) {
			return true
		}
	}
	return false
}

func isNotFound(err error) bool {
	return isAny(err, location.ErrNotFound, user.ErrNotFound, domainevent.ErrNotFound)
}

func isConflict(err error) bool {
	return isAny(err,
		user.ErrEmailTaken,
		user.ErrUsernameTaken,
		appevent.ErrSlugUsed,
		domainevent.ErrEventIsDraft,
	)
}

func isUnauthorized(err error) bool {
	return isAny(err,
		auth.ErrInvalidCredentials,
		auth.ErrAccountInactive,
		user.ErrInvalidCredentials,
		session.ErrUnauthenticated,
		echo.ErrUnauthorized,
	)
}
