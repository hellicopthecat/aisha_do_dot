package err

import (
	"net/http"

	"github.com/hellicopthecat/aisha_do_dot/jwt"
	"github.com/labstack/echo/v5"
)

func RequireClaims(e *echo.Context) (*jwt.AccessClaims, bool, error) {
	claims, err := jwt.ExportClaims(e)

	if err != nil {
		err := e.JSON(http.StatusUnauthorized, map[string]string{})
		return nil, false, err
	}

	return claims, true, nil
}
