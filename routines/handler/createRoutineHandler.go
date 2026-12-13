package handler

import (
	"log"
	"net/http"

	"github.com/golang-jwt/jwt/v5"
	"github.com/hellicopthecat/aisha_do_dot/commons/enums"
	aishaJwt "github.com/hellicopthecat/aisha_do_dot/jwt"
	routineDto "github.com/hellicopthecat/aisha_do_dot/routines/dtos"
	routineAccessDto "github.com/hellicopthecat/aisha_do_dot/routines_access/dtos"
	"github.com/labstack/echo/v5"
)

func (s RoutineHandler) CreateRoutineHandler(e *echo.Context) error {
	ctx := e.Request().Context()
	uu, _ := echo.ContextGet[*jwt.Token](e, "user")
	claim, _ := aishaJwt.ParseAccessToken(uu.Raw)

	var createRoutineBind routineDto.CreateRoutineDto

	if err := e.Bind(&createRoutineBind); err != nil {
		return e.JSON(
			http.StatusBadRequest,
			map[string]string{
				"status":  "FAILED",
				"message": "잘못된 요청입니다.",
				"reason":  err.Error(),
			},
		)
	}

	createRoutineBind.Owner_Id = claim.Id
	createRoutineBind.Email = claim.Email

	var createRoutineAccessBind routineAccessDto.CreateRoutineAccessDto
	createRoutineAccessBind.User_Email = claim.Email
	createRoutineAccessBind.Access = enums.AccessAccess
	createRoutineAccessBind.Editable = enums.AccessEditable
	createRoutineAccessBind.Access_User_Id = claim.Id

	err := s.routineService.CreateRoutineService(ctx, &createRoutineBind, &createRoutineAccessBind)
	if err != nil {

		log.Printf("루틴 생성 에러 :: %d", err)

		return e.JSON(
			http.StatusBadRequest,
			map[string]string{
				"status":  "FAILED",
				"message": "잘못된 요청입니다.",
				"reason":  err.Error(),
			},
		)
	}

	return e.JSON(
		http.StatusOK,
		map[string]string{
			"status":  "SUCCESS",
			"message": "루틴이 생성되었습니다.",
		},
	)
}
