package handler

import (
	"net/http"

	"github.com/hellicopthecat/aisha_do_dot/commons/err"
	"github.com/labstack/echo/v5"
)

func (h RoutineHandler) FindMyRoutineByUserIdHandler(e *echo.Context) error {
	ctx := e.Request().Context()

	claims, ok, err := err.RequireClaims(e)

	if !ok {
		return err
	}

	routines, err := h.routineService.FindMyRoutineByUserIdService(ctx, claims.Id)

	if err != nil {
		return e.JSON(http.StatusInternalServerError, map[string]string{
			"status":  "FAILED",
			"message": "생성된 루틴이 없습니다.",
			"reason":  err.Error(),
		})
	}
	if len(*routines) <= 0 {
		return e.JSON(http.StatusNoContent, map[string]string{
			"status":  "FAILED",
			"message": "생성된 루틴이 없습니다.",
		})

	}
	return e.JSON(http.StatusOK, map[string]any{
		"status":  "SUCCESS",
		"message": "루틴조회성공",
		"data":    routines,
	})
}
