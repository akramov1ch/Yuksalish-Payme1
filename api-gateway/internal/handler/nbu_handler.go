package handler

import (
	"api-gateway/internal/config"
	"bytes"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// NBUHandler API Gateway orqali nbu-service ga proxy qiladi.
type NBUHandler struct {
	config *config.Config
	client *http.Client
}

func NewNBUHandler(cfg *config.Config) *NBUHandler {
	return &NBUHandler{
		config: cfg,
		client: &http.Client{Timeout: 20 * time.Second},
	}
}

func (h *NBUHandler) Health(c *gin.Context) {
	h.proxyRequest(c, http.MethodGet, h.config.NBUServiceAddress+"/health", nil)
}

func (h *NBUHandler) Prepayment(c *gin.Context) {
	studentID := strings.TrimSpace(c.Param("student_id"))
	targetURL := strings.TrimRight(h.config.NBUServiceAddress, "/") + "/prepayment/" + studentID
	h.proxyRequest(c, http.MethodGet, targetURL, nil)
}

func (h *NBUHandler) Prepare(c *gin.Context) {
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": gin.H{"code": "BAD_REQUEST", "message": "request body o'qilmadi"}})
		return
	}
	h.proxyRequest(c, http.MethodPost, strings.TrimRight(h.config.NBUServiceAddress, "/")+"/prepare", body)
}

func (h *NBUHandler) Confirm(c *gin.Context) {
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": gin.H{"code": "BAD_REQUEST", "message": "request body o'qilmadi"}})
		return
	}
	h.proxyRequest(c, http.MethodPost, strings.TrimRight(h.config.NBUServiceAddress, "/")+"/confirm", body)
}

func (h *NBUHandler) Check(c *gin.Context) {
	operationID := strings.TrimSpace(c.Param("operation_id"))
	targetURL := strings.TrimRight(h.config.NBUServiceAddress, "/") + "/check/" + operationID
	h.proxyRequest(c, http.MethodGet, targetURL, nil)
}

func (h *NBUHandler) proxyRequest(c *gin.Context, method, url string, body []byte) {
	var bodyReader io.Reader
	if body != nil {
		bodyReader = bytes.NewReader(body)
	}

	req, err := http.NewRequestWithContext(c.Request.Context(), method, url, bodyReader)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": gin.H{"code": "INTERNAL_ERROR", "message": "proxy request yaratilmadi"}})
		return
	}

	req.Header.Set("Content-Type", "application/json")
	if h.config.NBUAPIKey != "" {
		req.Header.Set("Authorization", "Bearer "+h.config.NBUAPIKey)
	} else if auth := strings.TrimSpace(c.GetHeader("Authorization")); auth != "" {
		req.Header.Set("Authorization", auth)
	}

	resp, err := h.client.Do(req)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"success": false, "error": gin.H{"code": "NBU_UNAVAILABLE", "message": "nbu-service bilan aloqa bo'lmadi"}})
		return
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"success": false, "error": gin.H{"code": "BAD_GATEWAY", "message": "nbu-service javobi o'qilmadi"}})
		return
	}

	contentType := resp.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/json"
	}
	c.Data(resp.StatusCode, contentType, respBody)
}
