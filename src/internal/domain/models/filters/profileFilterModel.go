package filters

import "github.com/google/uuid"

type ProfileFilterModel struct {
	Id        *uuid.UUID
	Name      *string
	Range     *float32
	Gender    *string
	Sexuality *string
}
