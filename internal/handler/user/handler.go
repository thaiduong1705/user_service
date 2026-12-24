package user

import (
	service "user_service/internal/service/user"
	"github.com/thaiduong1705/common_pkgs/utils"

	"github.com/gin-gonic/gin"
)

// Handler serves the user endpoints.
type Handler interface {
	Register(c *gin.Context)
	Login(c *gin.Context)
	GetMyInfo(c *gin.Context)
	UpdateMyInfo(c *gin.Context)
}

type handler struct {
	svc service.Service
	vp  utils.PasswordUtil
}

// NewHandler creates a user Handler; vp validates the password strength.
func NewHandler(svc service.Service, vp utils.PasswordUtil) Handler {
	return &handler{svc: svc, vp: vp}
}
