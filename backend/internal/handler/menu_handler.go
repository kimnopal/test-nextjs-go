package handler

import (
	"menu-management-api/internal/dto"
	"menu-management-api/internal/service"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type MenuHandler struct {
	service   service.MenuService
	validator *validator.Validate
}

func NewMenuHandler(service service.MenuService) *MenuHandler {
	return &MenuHandler{
		service:   service,
		validator: validator.New(),
	}
}

// GetAllMenus godoc
// @Summary Get all menus
// @Description Get all menu items in a tree structure
// @Tags menus
// @Accept json
// @Produce json
// @Success 200 {object} dto.SuccessResponse{data=[]dto.MenuResponse}
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/menus [get]
func (h *MenuHandler) GetAllMenus(c *fiber.Ctx) error {
	menus, err := h.service.GetAllMenus()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{
			Error:   "Internal Server Error",
			Message: err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(dto.SuccessResponse{
		Message: "Menus retrieved successfully",
		Data:    menus,
	})
}

// GetMenuByID godoc
// @Summary Get menu by ID
// @Description Get a single menu item by ID
// @Tags menus
// @Accept json
// @Produce json
// @Param id path string true "Menu ID"
// @Success 200 {object} dto.SuccessResponse{data=models.Menu}
// @Failure 400 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/menus/{id} [get]
func (h *MenuHandler) GetMenuByID(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
			Error:   "Bad Request",
			Message: "Invalid menu ID format",
		})
	}

	menu, err := h.service.GetMenuByID(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(dto.ErrorResponse{
			Error:   "Not Found",
			Message: err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(dto.SuccessResponse{
		Message: "Menu retrieved successfully",
		Data:    menu,
	})
}

// CreateMenu godoc
// @Summary Create a new menu
// @Description Create a new menu item
// @Tags menus
// @Accept json
// @Produce json
// @Param menu body dto.CreateMenuRequest true "Menu data"
// @Success 201 {object} dto.SuccessResponse{data=models.Menu}
// @Failure 400 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/menus [post]
func (h *MenuHandler) CreateMenu(c *fiber.Ctx) error {
	var req dto.CreateMenuRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
			Error:   "Bad Request",
			Message: "Invalid request body",
			Details: err.Error(),
		})
	}

	if err := h.validator.Struct(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
			Error:   "Validation Error",
			Message: "Invalid input data",
			Details: err.Error(),
		})
	}

	menu, err := h.service.CreateMenu(&req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{
			Error:   "Internal Server Error",
			Message: err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(dto.SuccessResponse{
		Message: "Menu created successfully",
		Data:    menu,
	})
}

// UpdateMenu godoc
// @Summary Update a menu
// @Description Update an existing menu item
// @Tags menus
// @Accept json
// @Produce json
// @Param id path string true "Menu ID"
// @Param menu body dto.UpdateMenuRequest true "Menu data"
// @Success 200 {object} dto.SuccessResponse{data=models.Menu}
// @Failure 400 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/menus/{id} [put]
func (h *MenuHandler) UpdateMenu(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
			Error:   "Bad Request",
			Message: "Invalid menu ID format",
		})
	}

	var req dto.UpdateMenuRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
			Error:   "Bad Request",
			Message: "Invalid request body",
			Details: err.Error(),
		})
	}

	if err := h.validator.Struct(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
			Error:   "Validation Error",
			Message: "Invalid input data",
			Details: err.Error(),
		})
	}

	menu, err := h.service.UpdateMenu(id, &req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{
			Error:   "Internal Server Error",
			Message: err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(dto.SuccessResponse{
		Message: "Menu updated successfully",
		Data:    menu,
	})
}

// DeleteMenu godoc
// @Summary Delete a menu
// @Description Delete a menu item and all its children
// @Tags menus
// @Accept json
// @Produce json
// @Param id path string true "Menu ID"
// @Success 200 {object} dto.SuccessResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/menus/{id} [delete]
func (h *MenuHandler) DeleteMenu(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
			Error:   "Bad Request",
			Message: "Invalid menu ID format",
		})
	}

	if err := h.service.DeleteMenu(id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{
			Error:   "Internal Server Error",
			Message: err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(dto.SuccessResponse{
		Message: "Menu deleted successfully",
	})
}

// MoveMenu godoc
// @Summary Move menu to different parent
// @Description Move a menu item to a different parent node
// @Tags menus
// @Accept json
// @Produce json
// @Param id path string true "Menu ID"
// @Param move body dto.MoveMenuRequest true "Move data"
// @Success 200 {object} dto.SuccessResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/menus/{id}/move [patch]
func (h *MenuHandler) MoveMenu(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
			Error:   "Bad Request",
			Message: "Invalid menu ID format",
		})
	}

	var req dto.MoveMenuRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
			Error:   "Bad Request",
			Message: "Invalid request body",
			Details: err.Error(),
		})
	}

	if err := h.validator.Struct(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
			Error:   "Validation Error",
			Message: "Invalid input data",
			Details: err.Error(),
		})
	}

	if err := h.service.MoveMenu(id, &req); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{
			Error:   "Internal Server Error",
			Message: err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(dto.SuccessResponse{
		Message: "Menu moved successfully",
	})
}

// ReorderMenu godoc
// @Summary Reorder menu within same level
// @Description Reorder a menu item within the same parent level
// @Tags menus
// @Accept json
// @Produce json
// @Param id path string true "Menu ID"
// @Param reorder body dto.ReorderMenuRequest true "Reorder data"
// @Success 200 {object} dto.SuccessResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/menus/{id}/reorder [patch]
func (h *MenuHandler) ReorderMenu(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
			Error:   "Bad Request",
			Message: "Invalid menu ID format",
		})
	}

	var req dto.ReorderMenuRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
			Error:   "Bad Request",
			Message: "Invalid request body",
			Details: err.Error(),
		})
	}

	if err := h.validator.Struct(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
			Error:   "Validation Error",
			Message: "Invalid input data",
			Details: err.Error(),
		})
	}

	if err := h.service.ReorderMenu(id, &req); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{
			Error:   "Internal Server Error",
			Message: err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(dto.SuccessResponse{
		Message: "Menu reordered successfully",
	})
}

