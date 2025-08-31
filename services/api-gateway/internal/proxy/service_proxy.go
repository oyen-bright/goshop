package proxy

import (
	"bytes"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
)

type ServiceProxy struct {
	userServiceURL    string
	productServiceURL string
	orderServiceURL   string
}

func NewServiceProxy() *ServiceProxy {
	return &ServiceProxy{
		userServiceURL:    getServiceURL("USER_SERVICE_URL", "http://localhost:8080"),
		productServiceURL: getServiceURL("PRODUCT_SERVICE_URL", "http://localhost:8081"),
		orderServiceURL:   getServiceURL("ORDER_SERVICE_URL", "http://localhost:8082"),
	}
}

func getServiceURL(envKey, defaultURL string) string {
	if url := os.Getenv(envKey); url != "" {
		return url
	}
	return defaultURL
}

func (sp *ServiceProxy) ProxyRequest(c *gin.Context, targetURL string) {
	// Build the target URL
	targetURL = strings.TrimSuffix(targetURL, "/")
	
	// Create new request
	var body io.Reader
	if c.Request.Body != nil {
		bodyBytes, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read request body"})
			return
		}
		body = bytes.NewReader(bodyBytes)
	}

	// Determine the path to proxy
	path := c.Request.URL.Path
	
	// Map gateway paths to service paths
	switch {
	case strings.HasPrefix(path, "/api/v1/auth/register"):
		path = "/register"
	case strings.HasPrefix(path, "/api/v1/auth/login"):
		path = "/login"
	case strings.HasPrefix(path, "/api/v1/users/profile"):
		path = "/profile"
	case strings.HasPrefix(path, "/api/v1/products"):
		path = strings.TrimPrefix(path, "/api/v1")
	case strings.HasPrefix(path, "/api/v1/orders"):
		path = strings.TrimPrefix(path, "/api/v1")
	case strings.HasPrefix(path, "/api/v1/admin/orders"):
		path = strings.TrimPrefix(path, "/api/v1/admin")
	}

	// Add query parameters
	if c.Request.URL.RawQuery != "" {
		path += "?" + c.Request.URL.RawQuery
	}

	fullURL := targetURL + path

	req, err := http.NewRequest(c.Request.Method, fullURL, body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create request"})
		return
	}

	// Copy headers
	for key, values := range c.Request.Header {
		for _, value := range values {
			req.Header.Add(key, value)
		}
	}

	// Make the request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "Service unavailable"})
		return
	}
	defer resp.Body.Close()

	// Copy response headers
	for key, values := range resp.Header {
		for _, value := range values {
			c.Header(key, value)
		}
	}

	// Copy response body
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read response"})
		return
	}

	c.Data(resp.StatusCode, resp.Header.Get("Content-Type"), responseBody)
}

func (sp *ServiceProxy) GetUserServiceURL() string {
	return sp.userServiceURL
}

func (sp *ServiceProxy) GetProductServiceURL() string {
	return sp.productServiceURL
}

func (sp *ServiceProxy) GetOrderServiceURL() string {
	return sp.orderServiceURL
}
