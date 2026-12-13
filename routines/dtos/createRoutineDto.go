package dtos

import (
	"github.com/google/uuid"
	"github.com/hellicopthecat/aisha_do_dot/commons/enums"
)

type CreateRoutineDto struct {
	Id                 uuid.UUID
	Email              string
	Routine_Title      string         `json:"routine_title"`
	Routine_Desc       string         `json:"routine_desc"`
	Priority_One_Depth int64          `json:"priority_one_depth"`
	Category           enums.OneDepth `json:"category"`
	Owner_Id           uuid.UUID
}
