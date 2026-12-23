package middleware

import (
	"errors"
	"github.com/labstack/echo/v5"
	"net/http"
	"niverwizard/internal/domain/session"
	"niverwizard/internal/domain/user"
	"strings"
)

const principalKey = "niverwizard/middleware.principal"

type Principal struct {
	User    *user.User
	Session *session.Session
}

func PrincipalFromContext(c *echo.Context) (Principal, bool) {
	p, ok := c.Get(principalKey).(Principal)
	return p, ok
}

func RequireSession(
	sessions *session.Service,
	users *user.Service,
) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			authToken := getAuthorization(c.Request().Header)
			if authToken == "" {
				return echo.ErrUnauthorized
			}

			sess, err := sessions.Resolve(c.Request().Context(), authToken)
			if err != nil {
				if errors.Is(err, session.ErrUnauthenticated) {
					return echo.ErrUnauthorized
				}
				return err
			}
			currentUser, err := users.FindByID(c.Request().Context(), sess.UserID)
			if err != nil {
				if errors.Is(err, user.ErrNotFound) {
					return echo.ErrUnauthorized
				}
				return err
			}
			if !currentUser.IsActive() {
				return echo.ErrUnauthorized
			}

			c.Set(principalKey, Principal{User: currentUser, Session: sess})
			return next(c)
		}
	}
}

func getAuthorization(header http.Header) string {
	val := strings.TrimSpace(header.Get("Authorization"))
	if val == "" {
		return ""
	}

	if strings.HasPrefix(val, "Bearer") {
		return strings.TrimPrefix(val, "Bearer ")
	}
	return val
}
