package main

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

func getUserIDEcho(c echo.Context) string {
	if id, ok := c.Get("user_id").(string); ok {
		return id
	}
	return ""
}

func listItemsEcho(c echo.Context) error {
	userID := getUserIDEcho(c)
	list, err := store.ListItems(userID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, list)
}

func getItemEcho(c echo.Context) error {
	id := c.Param("id")
	userID := getUserIDEcho(c)
	item, err := store.GetItem(id, userID)
	if err != nil {
		if err == ErrNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, item)
}

func createItemEcho(c echo.Context) error {
	var item Item
	if err := c.Bind(&item); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	item.UserID = getUserIDEcho(c)
	if err := store.CreateItem(item); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusCreated, item)
}

func updateItemEcho(c echo.Context) error {
	id := c.Param("id")
	userID := getUserIDEcho(c)
	var item Item
	if err := c.Bind(&item); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	item.ID = id
	item.UserID = userID
	if err := store.UpdateItem(id, item); err != nil {
		if err == ErrNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, item)
}

func deleteItemEcho(c echo.Context) error {
	id := c.Param("id")
	userID := getUserIDEcho(c)
	if err := store.DeleteItem(id, userID); err != nil {
		if err == ErrNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.NoContent(http.StatusNoContent)
}
