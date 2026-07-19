package handler

import (
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"strings"

	"github.com/labstack/echo/v4"

	"tech-notes/internal/adapters/driving/http/httphelper"
	"tech-notes/internal/adapters/driving/http/middleware"
	"tech-notes/internal/core/domain"
	"tech-notes/internal/core/port"
)

type AIConfigHandler struct {
	service port.AIConfigService
}

func NewAIConfigHandler(service port.AIConfigService) *AIConfigHandler {
	return &AIConfigHandler{service: service}
}

type credentialTestRequest struct {
	Provider domain.AIProvider `json:"provider"`
	APIKey   string            `json:"api_key"`
}

type createCredentialRequest struct {
	Name   string `json:"name"`
	TestID string `json:"test_id"`
}

type updateCredentialNameRequest struct {
	Name string `json:"name"`
}

type replaceCredentialTestRequest struct {
	APIKey string `json:"api_key"`
}

type commitTestRequest struct {
	TestID string `json:"test_id"`
}

func (h *AIConfigHandler) ListCredentials(c echo.Context) error {
	profiles, err := h.service.ListCredentials(c.Request().Context())
	if err != nil {
		return httphelper.HandleError(c, err)
	}
	return httphelper.OK(c, profiles)
}

func (h *AIConfigHandler) TestCredential(c echo.Context) error {
	var req credentialTestRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request")
	}
	user := middleware.CurrentUser(c)
	result, err := h.service.StartCredentialTest(c.Request().Context(), domain.StartCredentialTestInput{
		Provider: req.Provider, APIKey: req.APIKey, UserID: user.ID,
	})
	if err != nil {
		return httphelper.HandleError(c, err)
	}
	return httphelper.OK(c, result)
}

func (h *AIConfigHandler) TestStoredCredential(c echo.Context) error {
	result, err := h.service.TestCredentialProfile(c.Request().Context(), c.Param("id"), middleware.CurrentUser(c).ID)
	if err != nil {
		return httphelper.HandleError(c, err)
	}
	return httphelper.OK(c, result)
}

func (h *AIConfigHandler) CreateCredential(c echo.Context) error {
	var req createCredentialRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request")
	}
	profile, err := h.service.CreateCredential(c.Request().Context(), req.Name, req.TestID, middleware.CurrentUser(c).ID)
	if err != nil {
		return httphelper.HandleError(c, err)
	}
	return httphelper.Created(c, profile)
}

func (h *AIConfigHandler) UpdateCredentialName(c echo.Context) error {
	var req updateCredentialNameRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request")
	}
	profile, err := h.service.UpdateCredentialName(c.Request().Context(), c.Param("id"), req.Name)
	if err != nil {
		return httphelper.HandleError(c, err)
	}
	return httphelper.OK(c, profile)
}

func (h *AIConfigHandler) TestCredentialReplacement(c echo.Context) error {
	var req replaceCredentialTestRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request")
	}
	result, err := h.service.StartCredentialTest(c.Request().Context(), domain.StartCredentialTestInput{
		APIKey: req.APIKey, UserID: middleware.CurrentUser(c).ID, TargetID: c.Param("id"),
	})
	if err != nil {
		return httphelper.HandleError(c, err)
	}
	return httphelper.OK(c, result)
}

func (h *AIConfigHandler) ReplaceCredential(c echo.Context) error {
	var req commitTestRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request")
	}
	profile, err := h.service.ReplaceCredential(c.Request().Context(), c.Param("id"), req.TestID, middleware.CurrentUser(c).ID)
	if err != nil {
		return httphelper.HandleError(c, err)
	}
	return httphelper.OK(c, profile)
}

func (h *AIConfigHandler) ListAgents(c echo.Context) error {
	configs, err := h.service.ListAgentConfigs(c.Request().Context())
	if err != nil {
		return httphelper.HandleError(c, err)
	}
	return httphelper.OK(c, configs)
}

func (h *AIConfigHandler) TestAgent(c echo.Context) error {
	var req domain.SaveAIAgentConfigInput
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request")
	}
	result, err := h.service.StartAgentConfigTest(c.Request().Context(), domain.StartAgentConfigTestInput{
		AgentID: c.Param("agent_id"), Config: req, UserID: middleware.CurrentUser(c).ID,
	})
	if err != nil {
		return httphelper.HandleError(c, err)
	}
	return httphelper.OK(c, result)
}

func (h *AIConfigHandler) SaveAgent(c echo.Context) error {
	var req commitTestRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request")
	}
	config, err := h.service.SaveAgentConfig(c.Request().Context(), c.Param("agent_id"), req.TestID, middleware.CurrentUser(c).ID)
	if err != nil {
		return httphelper.HandleError(c, err)
	}
	return httphelper.OK(c, config)
}

func (h *AIConfigHandler) RuntimeConfig(c echo.Context) error {
	config, err := h.service.RuntimeConfig(c.Request().Context())
	if err != nil {
		code := "AI_CONFIG_UNAVAILABLE"
		status := http.StatusServiceUnavailable
		if errors.Is(err, domain.ErrAIConfigIncomplete) {
			code = "AI_CONFIG_INCOMPLETE"
		}
		return c.JSON(status, map[string]string{
			"schema_version": domain.AIConfigSchemaVersion,
			"error_code":     code,
			"error":          code,
		})
	}
	c.Response().Header().Set(echo.HeaderCacheControl, "no-store")
	return c.JSON(http.StatusOK, config)
}

func (h *AIConfigHandler) TestCandidate(c echo.Context) error {
	candidate, err := h.service.TestCandidate(c.Request().Context(), c.Param("test_id"))
	if err != nil {
		status := http.StatusNotFound
		if !errors.Is(err, domain.ErrAIConfigTestExpired) && !errors.Is(err, domain.ErrNotFound) {
			status = http.StatusServiceUnavailable
		}
		return c.JSON(status, map[string]string{
			"schema_version": domain.AIConfigSchemaVersion,
			"error_code":     "CONFIG_TEST_UNAVAILABLE",
			"error":          "configuration test is unavailable",
		})
	}
	c.Response().Header().Set(echo.HeaderCacheControl, "no-store")
	return c.JSON(http.StatusOK, candidate)
}

func RequireArticleConfigServiceToken(expected string) echo.MiddlewareFunc {
	expected = strings.TrimSpace(expected)
	expectedHash := sha256.Sum256([]byte(expected))
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			host, _, err := net.SplitHostPort(c.Request().RemoteAddr)
			if err != nil {
				host = c.Request().RemoteAddr
			}
			address, err := netip.ParseAddr(strings.Trim(host, "[]"))
			if err != nil || (!address.IsPrivate() && !address.IsLoopback()) {
				return echo.NewHTTPError(http.StatusForbidden, "forbidden")
			}
			header := strings.TrimSpace(c.Request().Header.Get(echo.HeaderAuthorization))
			const prefix = "Bearer "
			if expected == "" || !strings.HasPrefix(header, prefix) {
				return echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
			}
			actual := strings.TrimSpace(strings.TrimPrefix(header, prefix))
			actualHash := sha256.Sum256([]byte(actual))
			if subtle.ConstantTimeCompare(actualHash[:], expectedHash[:]) != 1 {
				return echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
			}
			return next(c)
		}
	}
}
