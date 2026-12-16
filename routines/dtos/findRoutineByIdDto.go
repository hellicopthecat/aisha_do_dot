package dtos

import (
	"time"

	"github.com/google/uuid"
	"github.com/hellicopthecat/aisha_do_dot/commons/enums"
)

type FindRoutineByIdDto struct {
	Id                 uuid.UUID                  `json:"id"`                 //id
	Created_At         time.Time                  `json:"created_at"`         //created_at
	Updated_At         time.Time                  `json:"updated_at"`         //updated_at
	Created_By         string                     `json:"created_by"`         //created_by
	Updated_By         string                     `json:"updated_by"`         //updated_by
	Routine_Title      string                     `json:"routine_title"`      //routine_title
	Routine_Desc       *string                    `json:"routine_desc"`       //routine_desc
	Priority_One_Depth *int                       `json:"priority_one_depth"` //priority_one_depth
	Category           enums.OneDepth             `json:"category"`           //category
	User_Id            uuid.UUID                  `json:"user_id"`            //user_id
	User_Email         string                     `json:"user_email"`
	User_Name          string                     `json:"user_name"`
	Access_User        []FindRoutineByIdAccessDto `json:"access_user"`
}

type FindRoutineByIdAccessDto struct {
	Can_Access     enums.Access     `json:"can_access"`
	Editable       enums.AccessRole `json:"editable"`
	Access_User_Id uuid.UUID        `json:"access_user_id"`
}
