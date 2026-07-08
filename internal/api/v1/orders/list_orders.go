package orders

import (
	"net/http"

	auth "github.com/basalam/backbone-auth-go"
	"github.com/basalam/go-service-template/internal/services"
	"github.com/labstack/echo/v4"
)

// ListOrdersController handles GET /v1/orders with cursor pagination.
type ListOrdersController struct {
	Orders services.OrderService
}

// listOrdersResponse mirrors the Python cursor-page envelope.
type listOrdersResponse struct {
	Data       []OrderResource `json:"data"`
	NextCursor string          `json:"next_cursor,omitempty"`
	HasMore    bool            `json:"has_more"`
}

// Handle pages the authenticated user's orders newest-first.
func (ct *ListOrdersController) Handle(c echo.Context) error {
	user, err := auth.AssureAuthenticated(c)
	if err != nil {
		return err
	}

	var req ListOrdersRequest
	if err := c.Bind(&req); err != nil {
		return err
	}
	if err := c.Validate(req); err != nil {
		return err
	}

	page, err := ct.Orders.List(c.Request().Context(), user.ID, req.Cursor, req.Limit)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, listOrdersResponse{
		Data:       ResourcesFromModels(page.Items),
		NextCursor: page.NextCursor,
		HasMore:    page.HasMore,
	})
}
