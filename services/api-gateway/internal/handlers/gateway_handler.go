package handlers

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/oyen-bright/goshop/services/api-gateway/internal/proxy"
)

type GatewayHandler struct {
	serviceProxy *proxy.ServiceProxy
}

func NewGatewayHandler(serviceProxy *proxy.ServiceProxy) *GatewayHandler {
	return &GatewayHandler{
		serviceProxy: serviceProxy,
	}
}

func (h *GatewayHandler) ProxyToUserService(c *gin.Context) {
	h.serviceProxy.ProxyRequest(c, h.serviceProxy.GetUserServiceURL())
}

func (h *GatewayHandler) ProxyToProductService(c *gin.Context) {
	h.serviceProxy.ProxyRequest(c, h.serviceProxy.GetProductServiceURL())
}

func (h *GatewayHandler) ProxyToOrderService(c *gin.Context) {
	// Handle special case for admin routes
	if strings.HasPrefix(c.Request.URL.Path, "/api/v1/admin/orders") {
		// Modify the path for internal order service routes
		originalPath := c.Request.URL.Path
		if strings.Contains(originalPath, "/user/") {
			// Replace /api/v1/admin/orders/user/:user_id with /internal/orders/user/:user_id
			newPath := strings.Replace(originalPath, "/api/v1/admin/orders", "/internal/orders", 1)
			c.Request.URL.Path = newPath
		}
	}
	
	h.serviceProxy.ProxyRequest(c, h.serviceProxy.GetOrderServiceURL())
}
