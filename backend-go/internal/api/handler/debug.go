package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/model"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type DebugHandler struct {
	db *gorm.DB
}

func NewDebugHandler(db *gorm.DB) *DebugHandler {
	return &DebugHandler{db: db}
}

func (h *DebugHandler) CheckUser(c *gin.Context) {
	var user model.User
	err := h.db.Where("username = ?", "admin").First(&user).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "查询用户失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"username":      user.Username,
		"is_active":     user.IsActive,
		"has_password":  user.PasswordHash != "",
		"password_hash": user.PasswordHash,
		"hash_length":   len(user.PasswordHash),
	})
}

func (h *DebugHandler) TestLogin(c *gin.Context) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "请求参数解析失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"received_username": req.Username,
		"received_password": req.Password,
		"username_length":   len(req.Username),
		"password_length":   len(req.Password),
	})
}

func (h *DebugHandler) TestPassword(c *gin.Context) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "请求参数解析失败",
			"error":   err.Error(),
		})
		return
	}

	var user model.User
	err := h.db.Where("username = ?", req.Username).First(&user).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "查询用户失败",
			"error":   err.Error(),
		})
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"message":    "密码验证失败",
			"error":      err.Error(),
			"is_active":  user.IsActive,
			"hash_match": false,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":    "密码验证成功",
		"is_active":  user.IsActive,
		"hash_match": true,
	})
}

func (h *DebugHandler) SetPassword(c *gin.Context) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "请求参数解析失败",
			"error":   err.Error(),
		})
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "生成密码哈希失败",
			"error":   err.Error(),
		})
		return
	}

	result := h.db.Model(&model.User{}).Where("username = ?", req.Username).Update("password_hash", string(hash))
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "更新密码失败",
			"error":   result.Error.Error(),
		})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "用户不存在",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":      "密码更新成功",
		"password_hash": string(hash),
	})
}
