package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/middleware"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/model"
	authsvc "github.com/manufacturing-base/backend-go/internal/service/auth"
)

// OAuthHandler OAuth2.0 + SSO 单点登录
type OAuthHandler struct {
	svc *authsvc.OAuthService
}

func NewOAuthHandler(svc *authsvc.OAuthService) *OAuthHandler {
	return &OAuthHandler{svc: svc}
}

// =============== 提供方 CRUD (需要 admin) ===============

func (h *OAuthHandler) ListProviders(c *gin.Context) {
	activeOnly := c.Query("active_only") == "1" || c.Query("active_only") == "true"
	providers, err := h.svc.ListProviders(c.Request.Context(), activeOnly)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, providers)
}

func (h *OAuthHandler) GetProvider(c *gin.Context) {
	code := c.Param("code")
	p, err := h.svc.GetProvider(c.Request.Context(), code)
	if err != nil {
		writeOAuthErr(c, err)
		return
	}
	response.OK(c, p)
}

func (h *OAuthHandler) CreateProvider(c *gin.Context) {
	var req model.OAuthProvider
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	if err := h.svc.CreateProvider(c.Request.Context(), &req); err != nil {
		writeOAuthErr(c, err)
		return
	}
	response.OK(c, req)
}

func (h *OAuthHandler) UpdateProvider(c *gin.Context) {
	id := paramModelID(c)
	if id.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效 ID")
		return
	}
	var req model.OAuthProvider
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	p, err := h.svc.UpdateProvider(c.Request.Context(), id, &req)
	if err != nil {
		writeOAuthErr(c, err)
		return
	}
	response.OK(c, p)
}

func (h *OAuthHandler) DeleteProvider(c *gin.Context) {
	id := paramModelID(c)
	if id.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效 ID")
		return
	}
	if err := h.svc.DeleteProvider(c.Request.Context(), id); err != nil {
		writeOAuthErr(c, err)
		return
	}
	response.OK(c, map[string]bool{"ok": true})
}

// =============== OAuth2.0 流程(公开) ===============

// Authorize 重定向到第三方登录页
// GET /api/v1/auth/oauth/:code/authorize?redirect=...
func (h *OAuthHandler) Authorize(c *gin.Context) {
	code := c.Param("code")
	authURL, state, err := h.svc.GenerateAuthorizeURL(c.Request.Context(), code, c.Query("redirect"))
	if err != nil {
		writeOAuthErr(c, err)
		return
	}
	c.Header("X-OAuth-State", state)
	c.Redirect(http.StatusFound, authURL)
}

// Callback 第三方回调: GET /api/v1/auth/oauth/:code/callback?code=...&state=...
// 返回本系统 JWT
func (h *OAuthHandler) Callback(c *gin.Context) {
	code := c.Param("code")
	authCode := c.Query("code")
	state := c.Query("state")
	if authCode == "" || state == "" {
		response.Error(c, http.StatusBadRequest, 400, "缺少 code 或 state")
		return
	}
	result, err := h.svc.ExchangeCode(c.Request.Context(), code, authCode, state)
	if err != nil {
		writeOAuthErr(c, err)
		return
	}
	response.OK(c, result)
}

// =============== 绑定/解绑 ===============

func (h *OAuthHandler) ListMyBindings(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	bs, err := h.svc.ListBindings(c.Request.Context(), model.ID(userID))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, bs)
}

func (h *OAuthHandler) Unbind(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 401, "未认证")
		return
	}
	providerCode := c.Param("code")
	if err := h.svc.UnbindOAuth(c.Request.Context(), model.ID(userID), providerCode); err != nil {
		writeOAuthErr(c, err)
		return
	}
	response.OK(c, map[string]bool{"ok": true})
}

// =============== SSO ===============

// SAMLAuthnRequest 启动 SAML 登录
// GET /api/v1/auth/sso/:name/login
func (h *OAuthHandler) SAMLAuthnRequest(c *gin.Context) {
	name := c.Param("name")
	ssoURL, relayState, err := h.svc.GenerateSAMLAuthnRequest(c.Request.Context(), name)
	if err != nil {
		writeOAuthErr(c, err)
		return
	}
	c.Header("X-Relay-State", relayState)
	c.Redirect(http.StatusFound, ssoURL)
}

// SAMLAcs SAML 断言消费端点(ACS)
// POST /api/v1/auth/sso/:name/acs?SAMLResponse=...&RelayState=...
func (h *OAuthHandler) SAMLAcs(c *gin.Context) {
	name := c.Param("name")
	nameID := c.PostForm("nameID")
	if nameID == "" {
		nameID = c.Query("nameID")
	}
	relayState := c.PostForm("RelayState")
	if relayState == "" {
		relayState = c.Query("RelayState")
	}
	if nameID == "" || relayState == "" {
		response.Error(c, http.StatusBadRequest, 400, "缺少 nameID 或 RelayState")
		return
	}
	result, err := h.svc.ValidateSAMLAssertion(c.Request.Context(), name, nameID, relayState)
	if err != nil {
		writeOAuthErr(c, err)
		return
	}
	response.OK(c, result)
}

// SSOConfig CRUD (admin)
func (h *OAuthHandler) ListSSOConfigs(c *gin.Context) {
	configs, err := h.svc.ListSSOConfigs(c.Request.Context())
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, configs)
}

func (h *OAuthHandler) CreateSSOConfig(c *gin.Context) {
	var req model.SSOConfig
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数无效")
		return
	}
	if err := h.svc.CreateSSOConfig(c.Request.Context(), &req); err != nil {
		writeOAuthErr(c, err)
		return
	}
	response.OK(c, req)
}

func (h *OAuthHandler) DeleteSSOConfig(c *gin.Context) {
	id := paramModelID(c)
	if id.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效 ID")
		return
	}
	if err := h.svc.DeleteSSOConfig(c.Request.Context(), id); err != nil {
		writeOAuthErr(c, err)
		return
	}
	response.OK(c, map[string]bool{"ok": true})
}

// =============== Helpers ===============

func writeOAuthErr(c *gin.Context, err error) {
	switch {
	case errors.Is(err, authsvc.ErrOAuthProviderNotFound):
		response.Error(c, http.StatusNotFound, 404, err.Error())
	case errors.Is(err, authsvc.ErrOAuthConfigInvalid):
		response.Error(c, http.StatusBadRequest, 400, err.Error())
	case errors.Is(err, authsvc.ErrOAuthStateMismatch):
		response.Error(c, http.StatusBadRequest, 400, err.Error())
	case errors.Is(err, authsvc.ErrOAuthExchangeFailed), errors.Is(err, authsvc.ErrOAuthUserInfoFailed):
		response.Error(c, http.StatusBadGateway, 502, err.Error())
	case errors.Is(err, authsvc.ErrOAuthBindingNotFound):
		response.Error(c, http.StatusNotFound, 404, err.Error())
	case errors.Is(err, authsvc.ErrUserDisabled):
		response.Error(c, http.StatusForbidden, 403, err.Error())
	case errors.Is(err, authsvc.ErrSSONotConfigured), errors.Is(err, authsvc.ErrSSOInvalidSAML):
		response.Error(c, http.StatusBadRequest, 400, err.Error())
	default:
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
	}
}