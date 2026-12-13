package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"backend/models"
	"backend/services"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type Handler struct {
	db      *gorm.DB
	scraper *services.Scraper
	ai      *services.GeminiClient
	monitor *services.Monitor
}

func New(db *gorm.DB, scraper *services.Scraper, ai *services.GeminiClient) *Handler {
	return &Handler{db: db, scraper: scraper, ai: ai, monitor: services.NewMonitor(db, scraper, ai)}
}

func (h *Handler) CreateSite(c *fiber.Ctx) error {
	var input struct {
		Name          string `json:"name"`
		URL           string `json:"url"`
		CheckInterval int    `json:"check_interval"`
	}
	if err := c.BodyParser(&input); err != nil {
		return jsonError(c, fiber.StatusBadRequest, "invalid JSON body")
	}
	input.Name = strings.TrimSpace(input.Name)
	if input.Name == "" || input.CheckInterval < 1 || input.CheckInterval > 10080 {
		return jsonError(c, fiber.StatusBadRequest, "name is required and check_interval must be between 1 and 10080 minutes")
	}
	ctx, cancel := context.WithTimeout(c.UserContext(), 25*time.Second)
	defer cancel()
	content, hash, err := h.scraper.Fetch(ctx, input.URL)
	if err != nil {
		return jsonError(c, fiber.StatusBadRequest, err.Error())
	}
	tx := h.db.Begin()
	if tx.Error != nil {
		return jsonError(c, fiber.StatusInternalServerError, tx.Error.Error())
	}
	site := models.Site{Name: input.Name, URL: input.URL, IsActive: true, CheckInterval: input.CheckInterval}
	if err := tx.Create(&site).Error; err != nil {
		tx.Rollback()
		return jsonError(c, fiber.StatusInternalServerError, err.Error())
	}
	if err := tx.Create(&models.Snapshot{SiteID: site.ID, Content: content, Hash: hash}).Error; err != nil {
		tx.Rollback()
		return jsonError(c, fiber.StatusInternalServerError, err.Error())
	}
	if err := tx.Commit().Error; err != nil {
		return jsonError(c, fiber.StatusInternalServerError, err.Error())
	}
	return c.Status(fiber.StatusCreated).JSON(site)
}

func (h *Handler) ListSites(c *fiber.Ctx) error {
	sites := make([]models.Site, 0)
	if err := h.db.Order("created_at DESC").Find(&sites).Error; err != nil {
		return jsonError(c, fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(sites)
}

func (h *Handler) GetSite(c *fiber.Ctx) error {
	id, err := parseID(c.Params("id"))
	if err != nil {
		return jsonError(c, fiber.StatusBadRequest, "invalid site id")
	}
	var site models.Site
	if err := h.db.First(&site, id).Error; err != nil {
		return recordError(c, err)
	}
	return c.JSON(site)
}

func (h *Handler) DeleteSite(c *fiber.Ctx) error {
	id, err := parseID(c.Params("id"))
	if err != nil {
		return jsonError(c, fiber.StatusBadRequest, "invalid site id")
	}
	tx := h.db.Begin()
	if tx.Error != nil {
		return jsonError(c, fiber.StatusInternalServerError, tx.Error.Error())
	}
	var site models.Site
	if err := tx.First(&site, id).Error; err != nil {
		tx.Rollback()
		return recordError(c, err)
	}
	var changes []models.Change
	if err := tx.Where("site_id = ?", id).Find(&changes).Error; err != nil {
		tx.Rollback()
		return jsonError(c, fiber.StatusInternalServerError, err.Error())
	}
	for _, change := range changes {
		if err := tx.Where("change_id = ?", change.ID).Delete(&models.Summary{}).Error; err != nil {
			tx.Rollback()
			return jsonError(c, fiber.StatusInternalServerError, err.Error())
		}
	}
	if err := tx.Where("site_id = ?", id).Delete(&models.Change{}).Error; err != nil {
		tx.Rollback()
		return jsonError(c, fiber.StatusInternalServerError, err.Error())
	}
	if err := tx.Where("site_id = ?", id).Delete(&models.Snapshot{}).Error; err != nil {
		tx.Rollback()
		return jsonError(c, fiber.StatusInternalServerError, err.Error())
	}
	if err := tx.Delete(&site).Error; err != nil {
		tx.Rollback()
		return jsonError(c, fiber.StatusInternalServerError, err.Error())
	}
	if err := tx.Commit().Error; err != nil {
		return jsonError(c, fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(fiber.Map{"message": "site deleted"})
}

func (h *Handler) PatchSite(c *fiber.Ctx) error {
	id, err := parseID(c.Params("id"))
	if err != nil {
		return jsonError(c, fiber.StatusBadRequest, "invalid site id")
	}
	var input struct {
		Name          *string `json:"name"`
		URL           *string `json:"url"`
		IsActive      *bool   `json:"is_active"`
		CheckInterval *int    `json:"check_interval"`
	}
	if err := c.BodyParser(&input); err != nil {
		return jsonError(c, fiber.StatusBadRequest, "invalid JSON body")
	}
	var site models.Site
	if err := h.db.First(&site, id).Error; err != nil {
		return recordError(c, err)
	}
	updates := make(map[string]any)
	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			return jsonError(c, fiber.StatusBadRequest, "name cannot be empty")
		}
		updates["name"] = name
	}
	if input.IsActive != nil {
		updates["is_active"] = *input.IsActive
	}
	if input.CheckInterval != nil {
		if *input.CheckInterval < 1 || *input.CheckInterval > 10080 {
			return jsonError(c, fiber.StatusBadRequest, "check_interval must be between 1 and 10080 minutes")
		}
		updates["check_interval"] = *input.CheckInterval
	}
	if input.URL != nil && *input.URL != site.URL {
		ctx, cancel := context.WithTimeout(c.UserContext(), 25*time.Second)
		defer cancel()
		content, hash, err := h.scraper.Fetch(ctx, *input.URL)
		if err != nil {
			return jsonError(c, fiber.StatusBadRequest, err.Error())
		}
		tx := h.db.Begin()
		if tx.Error != nil {
			return jsonError(c, fiber.StatusInternalServerError, tx.Error.Error())
		}
		if err := tx.Model(&site).Updates(map[string]any{"url": *input.URL}).Error; err != nil {
			tx.Rollback()
			return jsonError(c, fiber.StatusInternalServerError, err.Error())
		}
		if err := tx.Create(&models.Snapshot{SiteID: site.ID, Content: content, Hash: hash}).Error; err != nil {
			tx.Rollback()
			return jsonError(c, fiber.StatusInternalServerError, err.Error())
		}
		delete(updates, "url")
		if len(updates) == 0 {
			if err := tx.Commit().Error; err != nil {
				return jsonError(c, fiber.StatusInternalServerError, err.Error())
			}
			if err := h.db.First(&site, id).Error; err != nil {
				return jsonError(c, fiber.StatusInternalServerError, err.Error())
			}
			return c.JSON(site)
		}
		if err := tx.Model(&site).Updates(updates).Error; err != nil {
			tx.Rollback()
			return jsonError(c, fiber.StatusInternalServerError, err.Error())
		}
		if err := tx.Commit().Error; err != nil {
			return jsonError(c, fiber.StatusInternalServerError, err.Error())
		}
	} else if len(updates) > 0 {
		if err := h.db.Model(&site).Updates(updates).Error; err != nil {
			return jsonError(c, fiber.StatusInternalServerError, err.Error())
		}
	}
	if err := h.db.First(&site, id).Error; err != nil {
		return jsonError(c, fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(site)
}

type SummaryResponse struct {
	Summary string          `json:"summary"`
	Details json.RawMessage `json:"details"`
}

type ChangeResponse struct {
	ID            uint             `json:"id"`
	OldSnapshotID uint             `json:"old_snapshot_id"`
	NewSnapshotID uint             `json:"new_snapshot_id"`
	CreatedAt     time.Time        `json:"created_at"`
	Status        string           `json:"status"`
	Diff          string           `json:"diff"`
	Summary       *SummaryResponse `json:"summary"`
}

func (h *Handler) ListHistory(c *fiber.Ctx) error {
	siteID, err := parseID(c.Params("siteId"))
	if err != nil {
		return jsonError(c, fiber.StatusBadRequest, "invalid site id")
	}
	var site models.Site
	if err := h.db.First(&site, siteID).Error; err != nil {
		return recordError(c, err)
	}
	var changes []models.Change
	if err := h.db.Where("site_id = ?", siteID).Order("created_at DESC").Find(&changes).Error; err != nil {
		return jsonError(c, fiber.StatusInternalServerError, err.Error())
	}
	history := make([]ChangeResponse, 0, len(changes))
	for _, change := range changes {
		response, err := h.changeResponse(change)
		if err != nil {
			return jsonError(c, fiber.StatusInternalServerError, err.Error())
		}
		history = append(history, response)
	}
	return c.JSON(fiber.Map{
		"site":    fiber.Map{"id": site.ID, "name": site.Name, "url": site.URL},
		"history": history,
	})
}

func (h *Handler) GetChange(c *fiber.Ctx) error {
	id, err := parseID(c.Params("id"))
	if err != nil {
		return jsonError(c, fiber.StatusBadRequest, "invalid change id")
	}
	var change models.Change
	if err := h.db.First(&change, id).Error; err != nil {
		return recordError(c, err)
	}
	response, err := h.changeResponse(change)
	if err != nil {
		return jsonError(c, fiber.StatusInternalServerError, err.Error())
	}
	var site models.Site
	if err := h.db.First(&site, change.SiteID).Error; err != nil {
		return jsonError(c, fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(fiber.Map{"site": site, "change": response})
}

func (h *Handler) RetryChange(c *fiber.Ctx) error {
	id, err := parseID(c.Params("id"))
	if err != nil {
		return jsonError(c, fiber.StatusBadRequest, "invalid change id")
	}
	var change models.Change
	if err := h.db.First(&change, id).Error; err != nil {
		return recordError(c, err)
	}
	if change.Status != models.ChangeFailed {
		return jsonError(c, fiber.StatusConflict, "only failed changes can be retried")
	}
	if err := h.monitor.ProcessChange(id); err != nil {
		return jsonError(c, fiber.StatusBadGateway, err.Error())
	}
	return h.GetChange(c)
}

func (h *Handler) changeResponse(change models.Change) (ChangeResponse, error) {
	response := ChangeResponse{
		ID: change.ID, OldSnapshotID: change.OldSnapshotID, NewSnapshotID: change.NewSnapshotID,
		CreatedAt: change.CreatedAt, Status: change.Status, Diff: change.Diff,
	}
	var summary models.Summary
	err := h.db.Where("change_id = ?", change.ID).First(&summary).Error
	if err == nil {
		if !json.Valid([]byte(summary.Details)) {
			return response, fmt.Errorf("summary %d contains invalid details JSON", summary.ID)
		}
		response.Summary = &SummaryResponse{Summary: summary.Summary, Details: json.RawMessage(summary.Details)}
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return response, err
	}
	return response, nil
}

func parseID(value string) (uint, error) {
	id, err := strconv.ParseUint(value, 10, 32)
	if err != nil || id == 0 {
		return 0, errors.New("id must be a positive integer")
	}
	return uint(id), nil
}

func recordError(c *fiber.Ctx, err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return jsonError(c, fiber.StatusNotFound, "record not found")
	}
	return jsonError(c, fiber.StatusInternalServerError, err.Error())
}

func jsonError(c *fiber.Ctx, status int, message string) error {
	return c.Status(status).JSON(fiber.Map{"error": message})
}
