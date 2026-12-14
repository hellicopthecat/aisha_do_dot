package dtos

import (
	"time"

	"github.com/google/uuid"
	"github.com/hellicopthecat/aisha_do_dot/commons/enums"
)

type FindMyRoutineByUserIdDto struct {
	Id                 uuid.UUID      `json:"id"`
	Created_At         time.Time      `json:"created_at"`
	Updated_At         time.Time      `json:"updated_at"`
	Created_By         string         `json:"created_by"`
	Updated_By         string         `json:"updated_by"`
	Routine_Title      string         `json:"routine_title"`
	Routine_Desc       string         `json:"routine_desc"`
	Priority_One_Depth int            `json:"priority_one_depth"`
	Category           enums.OneDepth `json:"category"`
	User_Id            uuid.UUID      `json:"-"`
}
