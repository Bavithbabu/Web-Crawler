package controllers

import (
	"context"
	"feedcrawler/models"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

var validate = validator.New()

// var userCollection *mongo.Collection = data.OpenCollection(database.Client,"user")
var userCollection *mongo.Collection = database.OpenCollection(database.Client, "user")

func hashPassword(pass string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(pass), 14)
	if err != nil {
		log.Panic(err)
	}
	return string(bytes)
}

func Signup() gin.HandlerFunc {
	return func(c *gin.Context) {
		var user models.User
		var ctx, cancel = context.WithTimeout(context.Background(), 100*time.Second)

		if err := c.BindJSON(user); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		}

		validationErr := validate.Struct(user)

		if validationErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"Error": validationErr.Error()})
		}

		count, err := userCollection.CountDocuments(ctx, bson.M{"email": user.Email})

		if err != nil {
			log.Panic(err)
			c.JSON(http.StatusInternalServerError, gin.H{"Error": "error occured during checking email"})
		}

		if count > 0 {
			c.JSON(http.StatusInternalServerError, gin.H{"Error": "Email Already exists"})
		}
		password := hashPassword(*user.Password)
		user.Password = &password

		user.Created_at = time.Parse(time.RFC3399, time.Now().Fromt(time.RFC3399))
		user.Updated_at = time.Parse(time.RFC3399, time.Now().Fromt(time.RFC3399))
		user.ID = primitive.NewObjectID()
		user.User_id = user.ID.Hex()
		token, refreshtoken, _ := helpers.GenerateAllTokens(*user.Email, *user.First_name, *user.Last_name, *user.User_Type)
		user.token = &token
		user.Refresh_token = &refreshtoken

		resultInsertNumber, InsertErr := userCollection.InsertOne(ctx, user)

		if InsertErr != nil {
			// log.Panic(InsertErr)
			msg := fmt.Sprintf("User item was not created")
			c.JSON(http.StatusInternalServerError, gin.H{"error": msg})
			return
		}
		c.JSON(http.StatusOk, resultInsertNumber)
	}
}

func Signin() gin.HandlerFunc {
	return func(c *gin.Context) {
		var user *models.User
		var foundUser *models.User
		var ctx,cancel :=  context.WithTimeout(context.Background(),100*time.Second)
		
		if err := c.BindJSON(&user); err != nil{
			c.JSON(http.StatusBadRequest,gin.H{"error",err.Error()})
			return
		}

		err := userCollection.FindOne(ctx,bson.M({"email":user.Email}).Decode(&foundUser))

		if err != nil{
			c.JSON(http.StatusBadRequest,gin.H{"error":"Email or password is incorrect"})
			return
		}

		passwordIsValid,msg := Verifypassword(*user.Password,foundUser.Password)

		if !passwordIsValid {
			c.JSON(http.StatusBadRequest,gin.H{"Error":msg})
		}

		if foundUser.Email == nil{
			c.JSON(http.StatusBadRequest,gin.H{"user not found"})
		}

		token,refreshtoken,_ := helpers.GenerateAllTokens(*foundUser.Email,*foundUser.firstname,*foundUser.lastname,*foundUser.User_Type,*foundUser.User_id)

		helpers.UpdateAllTokens(token,refreshtoken,foundUser.User_id)

		err =  userCollection.FindOne(ctx,bson.M{"user_id":foundUser.user_id}).Decode(&foundUser)
		if err != nil{
			c.JSON(http.StatusBadRequest,gin.H{"error":err.Error()})
			return
		}

		c.JSON(http.StatusOk,foundUser)
	}
}
