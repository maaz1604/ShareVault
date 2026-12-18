package handlers

import (
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"sharevault/config"
	"sharevault/middleware"
	"sharevault/models"
	"sharevault/utils"
	"strings"
	"time"
)

type API struct {
	DB     *gorm.DB
	Config config.Config
}

func check(c *gin.Context, err error) bool {
	if err == nil {
		return true
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		utils.Fail(c, 404, "Resource unavailable")
	} else if errors.Is(err, gorm.ErrDuplicatedKey) {
		utils.Fail(c, 409, "Already exists")
	} else {
		utils.Fail(c, 500, "Could not complete request")
	}
	return false
}

type Credentials struct {
	Email    string `binding:"required,email,max=254"`
	Password string `binding:"required,min=8"`
	Name     string `binding:"max=80"`
}

func (a API) Auth(register bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input Credentials
		if !utils.Bind(c, &input) {
			return
		}
		name := strings.TrimSpace(input.Name)
		if len(input.Password) > 72 || register && name == "" {
			utils.Fail(c, 400, "Check name and password length")
			return
		}
		email := strings.ToLower(input.Email)
		var user models.User
		status := 200
		if register {
			hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
			if !check(c, err) {
				return
			}
			user = models.User{Name: name, Email: email, PasswordHash: string(hash)}
			if !check(c, a.DB.Create(&user).Error) {
				return
			}
			status = 201
		} else {
			err := a.DB.Where("email = ?", email).First(&user).Error
			if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
				check(c, err)
				return
			}
			if err != nil || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password)) != nil {
				utils.Fail(c, 401, "Incorrect email or password")
				return
			}
		}
		claims := middleware.Claims{ID: user.ID, RegisteredClaims: jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(time.Now().Add(8 * time.Hour))}}
		token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(a.Config.Secret)
		if check(c, err) {
			c.JSON(status, gin.H{"token": token, "user": user})
		}
	}
}
func (a API) Profile(c *gin.Context) {
	var u models.User
	if check(c, a.DB.First(&u, c.GetUint("user")).Error) {
		c.JSON(200, u)
	}
}
