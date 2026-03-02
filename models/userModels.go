package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type User struct {
	Id            primitive.ObjectID `bson:"_id"`
	First_name    *string            `json:"firstname"`
	Last_name     *string            `json:"lastname"`
	Email         *string            `json:"email" validate:"email,required"`
	Password	  *string 			 `json:"password"`
	Phone         *string            `json:"phone"`
	Token         *string            `json:"token"`
	Refresh_token *string            `json:"refreshtoken"`
	User_Type     *string            `json:"usertype"`
	Created_at    time.Time          `json:"createdat"`
	Updated_at    time.Time          `json:"updatedat"`
	User_id       string             `json:"userid"`
}
