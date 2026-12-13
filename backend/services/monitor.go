package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"backend/models"

	"gorm.io/gorm"
)

type summarizer interface {
	Summarize(context.Context, string, string, string, string) (AIResult, error)
}

type Monitor struct {
	db      *gorm.DB
	scraper *Scraper
	ai      summarizer
	mu      sync.Mutex
	siteMu  map[uint]*sync.Mutex
}

func NewMonitor(db *gorm.DB, scraper *Scraper, ai summarizer) *Monitor {
	return &Monitor{db: db, scraper: scraper, ai: ai, siteMu: make(map[uint]*sync.Mutex)}
}

func (m *Monitor) RecoverInterruptedChanges() error {
	return m.db.Model(&models.Change{}).
		Where("status = ?", models.ChangeProcessing).
		Update("status", models.ChangePending).Error
}

func (m *Monitor) RunOnce() {
	if err := m.checkDueSites(); err != nil {
		fmt.Printf("monitor sites: %v\n", err)
	}
	var pending []models.Change
	if err := m.db.Where("status = ?", models.ChangePending).Order("created_at ASC").Find(&pending).Error; err != nil {
		fmt.Printf("load pending changes: %v\n", err)
		return
	}
	for _, change := range pending {
		if err := m.processChange(change.ID); err != nil {
			fmt.Printf("process change %d: %v\n", change.ID, err)
		}
	}
}

func (m *Monitor) checkDueSites() error {
	var sites []models.Site
	if err := m.db.Where("is_active = ?", true).Find(&sites).Error; err != nil {
		return fmt.Errorf("load active sites: %w", err)
	}
	now := time.Now().UTC()
	for _, site := range sites {
		if site.LastCheckedAt != nil && now.Sub(*site.LastCheckedAt) < time.Duration(site.CheckInterval)*time.Minute {
			continue
		}
		lock := m.siteLock(site.ID)
		if !lock.TryLock() {
			continue
		}
		m.checkSite(site, now)
		lock.Unlock()
	}
	return nil
}

func (m *Monitor) checkSite(site models.Site, now time.Time) {
	defer func() {
		if err := m.db.Model(&models.Site{}).Where("id = ?", site.ID).Update("last_checked_at", now).Error; err != nil {
			fmt.Printf("update last checked for site %d: %v\n", site.ID, err)
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	content, hash, err := m.scraper.Fetch(ctx, site.URL)
	if err != nil {
		fmt.Printf("fetch site %d: %v\n", site.ID, err)
		return
	}
	var previous models.Snapshot
	err = m.db.Where("site_id = ?", site.ID).Order("id DESC").First(&previous).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		if createErr := m.db.Create(&models.Snapshot{SiteID: site.ID, Content: content, Hash: hash}).Error; createErr != nil {
			fmt.Printf("create initial snapshot for site %d: %v\n", site.ID, createErr)
		}
		return
	}
	if err != nil {
		fmt.Printf("load latest snapshot for site %d: %v\n", site.ID, err)
		return
	}
	if previous.Hash == hash {
		return
	}

	tx := m.db.Begin()
	if tx.Error != nil {
		fmt.Printf("begin change transaction for site %d: %v\n", site.ID, tx.Error)
		return
	}
	newSnapshot := models.Snapshot{SiteID: site.ID, Content: content, Hash: hash}
	if err := tx.Create(&newSnapshot).Error; err != nil {
		tx.Rollback()
		fmt.Printf("save snapshot for site %d: %v\n", site.ID, err)
		return
	}
	change := models.Change{
		SiteID: site.ID, OldSnapshotID: previous.ID, NewSnapshotID: newSnapshot.ID,
		Diff: BuildDiff(previous.Content, content), Status: models.ChangePending,
	}
	if err := tx.Create(&change).Error; err != nil {
		tx.Rollback()
		fmt.Printf("save change for site %d: %v\n", site.ID, err)
		return
	}
	if err := tx.Commit().Error; err != nil {
		fmt.Printf("commit change for site %d: %v\n", site.ID, err)
	}
}

func (m *Monitor) ProcessChange(id uint) error {
	return m.processChange(id)
}

func (m *Monitor) processChange(id uint) error {
	var change models.Change
	if err := m.db.First(&change, id).Error; err != nil {
		return err
	}
	if change.Status != models.ChangePending && change.Status != models.ChangeFailed {
		return fmt.Errorf("change %d is not pending or failed", id)
	}
	result := m.db.Model(&models.Change{}).
		Where("id = ? AND status IN ?", id, []string{models.ChangePending, models.ChangeFailed}).
		Update("status", models.ChangeProcessing)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("change %d is already being processed", id)
	}
	fail := func(err error) error {
		if updateErr := m.db.Model(&models.Change{}).Where("id = ?", id).Update("status", models.ChangeFailed).Error; updateErr != nil {
			return fmt.Errorf("%v; also failed to update status: %w", err, updateErr)
		}
		return err
	}

	var site models.Site
	if err := m.db.First(&site, change.SiteID).Error; err != nil {
		return fail(fmt.Errorf("load site: %w", err))
	}
	var oldSnapshot, newSnapshot models.Snapshot
	if err := m.db.First(&oldSnapshot, change.OldSnapshotID).Error; err != nil {
		return fail(fmt.Errorf("load old snapshot: %w", err))
	}
	if err := m.db.First(&newSnapshot, change.NewSnapshotID).Error; err != nil {
		return fail(fmt.Errorf("load new snapshot: %w", err))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Second)
	defer cancel()
	resultAI, err := m.ai.Summarize(ctx, site.URL, oldSnapshot.Content, newSnapshot.Content, change.Diff)
	if err != nil {
		return fail(fmt.Errorf("Gemini analysis: %w", err))
	}
	details, err := json.Marshal(resultAI.Details)
	if err != nil {
		return fail(fmt.Errorf("encode summary details: %w", err))
	}
	tx := m.db.Begin()
	if tx.Error != nil {
		return fail(tx.Error)
	}
	summary := models.Summary{ChangeID: change.ID, Summary: resultAI.Summary, Details: string(details)}
	if err := tx.Where(models.Summary{ChangeID: change.ID}).Assign(summary).FirstOrCreate(&summary).Error; err != nil {
		tx.Rollback()
		return fail(fmt.Errorf("save summary: %w", err))
	}
	if err := tx.Model(&models.Change{}).Where("id = ?", change.ID).Update("status", models.ChangeCompleted).Error; err != nil {
		tx.Rollback()
		return fail(fmt.Errorf("complete change: %w", err))
	}
	if err := tx.Commit().Error; err != nil {
		return fail(fmt.Errorf("commit summary: %w", err))
	}
	return nil
}

func (m *Monitor) siteLock(id uint) *sync.Mutex {
	m.mu.Lock()
	defer m.mu.Unlock()
	lock, exists := m.siteMu[id]
	if !exists {
		lock = &sync.Mutex{}
		m.siteMu[id] = lock
	}
	return lock
}
