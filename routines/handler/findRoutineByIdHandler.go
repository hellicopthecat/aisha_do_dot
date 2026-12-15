package handler

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/hellicopthecat/aisha_do_dot/commons/err"
	"github.com/hellicopthecat/aisha_do_dot/commons/res"
	"github.com/hellicopthecat/aisha_do_dot/routines/dtos"
	"github.com/labstack/echo/v5"
)

func (h RoutineHandler) FindRoutineByIdHandler(e *echo.Context) error {
	ctx := e.Request().Context()
	claims, ok, err := err.RequireClaims(e)

	if !ok {
		return err
	}

	routineId := e.Param("id")
	uid, err := uuid.Parse(routineId)
	if err != nil {
		return e.JSON(http.StatusInternalServerError, map[string]string{})
	}

	routine, err := h.routineService.FindRoutineByIdService(ctx, claims.Id, uid)

	return e.JSON(http.StatusOK, res.SuccessResponse[*dtos.FindRoutineByIdDto]{
		Status:  "SUCCESS",
		Message: "루틴조회성공",
		Data:    routine,
	})
}
