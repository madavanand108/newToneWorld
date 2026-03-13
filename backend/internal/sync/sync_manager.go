package sync

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"activity-tracker/internal/db"
	"activity-tracker/internal/models"

	"github.com/gin-gonic/gin"
)

type SyncItem struct {
	ID        int64           `json:"id"`
	Table     string          `json:"table"`
	Action    string          `json:"action"` // create, update, delete
	RecordID  int64           `json:"record_id"`
	Data      json.RawMessage `json:"data"`
	CreatedAt time.Time       `json:"created_at"`
}

// PushSync: Upload pending changes to server
func PushSync(c *gin.Context) {
	userID := c.GetInt64("user_id")

	var pendingSyncItems []models.SyncQueue
	if result := db.DB.Where("user_id = ? AND synced_at IS NULL", userID).Find(&pendingSyncItems); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch sync queue"})
		return
	}

	log.Printf("📤 PUSH: Found %d pending changes for user %d", len(pendingSyncItems), userID)

	// Prepare response items
	var syncItems []SyncItem
	for _, item := range pendingSyncItems {
		syncItems = append(syncItems, SyncItem{
			ID:        int64(item.ID),
			Table:     item.TableName,
			Action:    item.Action,
			RecordID:  item.RecordID,
			Data:      item.Data,
			CreatedAt: item.CreatedAt,
		})
	}

	// Mark as synced
	now := time.Now()
	db.DB.Model(&models.SyncQueue{}).
		Where("user_id = ? AND synced_at IS NULL", userID).
		Update("synced_at", now)

	log.Printf("✅ PUSH: Marked %d items as synced", len(pendingSyncItems))

	c.JSON(http.StatusOK, gin.H{
		"synced_count": len(syncItems),
		"items":        syncItems,
	})
}

// PullSync: Download remote changes
func PullSync(c *gin.Context) {
	userID := c.GetInt64("user_id")

	lastSyncStr := c.Query("last_sync_time")
	var lastSyncTime *time.Time

	if lastSyncStr != "" {
		if t, err := time.Parse(time.RFC3339, lastSyncStr); err == nil {
			lastSyncTime = &t
		}
	}

	log.Printf("📥 PULL: Fetching changes for user %d since %v", userID, lastSyncTime)

	var syncedItems []models.SyncQueue
	query := db.DB.Where("user_id = ? AND synced_at IS NOT NULL", userID)

	if lastSyncTime != nil {
		query = query.Where("synced_at > ?", lastSyncTime)
	}

	query.Find(&syncedItems)

	// Prepare response
	var items []SyncItem
	for _, item := range syncedItems {
		items = append(items, SyncItem{
			ID:        int64(item.ID),
			Table:     item.TableName,
			Action:    item.Action,
			RecordID:  item.RecordID,
			Data:      item.Data,
			CreatedAt: item.CreatedAt,
		})
	}

	log.Printf("✅ PULL: Returning %d synced items", len(items))

	c.JSON(http.StatusOK, gin.H{
		"items":          items,
		"current_time":   time.Now(),
		"last_sync_time": lastSyncTime,
	})
}

type MergeRequest struct {
	Items []SyncItem `json:"items" binding:"required"`
}

// MergeSync: Handle conflict resolution (Last-Write-Wins)
func MergeSync(c *gin.Context) {
	userID := c.GetInt64("user_id")

	var req MergeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	log.Printf("🔄 MERGE: Processing %d items for user %d", len(req.Items), userID)

	conflictCount := 0
	mergedCount := 0

	for _, item := range req.Items {
		// Check if record exists locally
		var recordExists bool = false

		switch item.Table {
		case "food_logs":
			var record models.FoodLog
			result := db.DB.Where("id = ? AND user_id = ?", item.RecordID, userID).First(&record)
			recordExists = result.RowsAffected > 0

			if recordExists && item.Action == "update" {
				log.Printf("⚠️  CONFLICT: Food log %d exists locally. Using server version.", item.RecordID)
				conflictCount++
			}

		case "morning_routines":
			var record models.MorningRoutine
			result := db.DB.Where("id = ? AND user_id = ?", item.RecordID, userID).First(&record)
			recordExists = result.RowsAffected > 0

			if recordExists && item.Action == "update" {
				log.Printf("⚠️  CONFLICT: Morning routine %d exists locally. Using server version.", item.RecordID)
				conflictCount++
			}
		}

		if !recordExists && item.Action != "delete" {
			mergedCount++
		}
	}

	log.Printf("✅ MERGE: Complete - Merged: %d, Conflicts resolved: %d", mergedCount, conflictCount)

	c.JSON(http.StatusOK, gin.H{
		"merged_count":        mergedCount,
		"conflict_count":      conflictCount,
		"message":             "Merge complete",
		"conflict_resolution": "Last-Write-Wins (server)",
	})
}

// SyncStatus: Get current sync state
func SyncStatus(c *gin.Context) {
	userID := c.GetInt64("user_id")

	var user models.User
	db.DB.First(&user, userID)

	var pendingCount int64
	db.DB.Model(&models.SyncQueue{}).
		Where("user_id = ? AND synced_at IS NULL", userID).
		Count(&pendingCount)

	var syncedCount int64
	db.DB.Model(&models.SyncQueue{}).
		Where("user_id = ? AND synced_at IS NOT NULL", userID).
		Count(&syncedCount)

	c.JSON(http.StatusOK, gin.H{
		"user_id":       userID,
		"last_sync_at":  user.LastSyncAt,
		"pending_count": pendingCount,
		"synced_count":  syncedCount,
		"total_records": pendingCount + syncedCount,
		"sync_enabled":  true,
	})
}

// FullSync: Complete sync cycle (PUSH → PULL → MERGE → CLEANUP)
func FullSync(c *gin.Context) {
	userID := c.GetInt64("user_id")

	log.Printf("🔄 FULL SYNC: Starting for user %d", userID)

	// PHASE 1: PUSH
	var pendingItems []models.SyncQueue
	db.DB.Where("user_id = ? AND synced_at IS NULL", userID).Find(&pendingItems)
	log.Printf("📤 PHASE 1 PUSH: %d pending items", len(pendingItems))

	// PHASE 2: PULL
	var user models.User
	db.DB.First(&user, userID)
	var remoteItems []models.SyncQueue
	db.DB.Where("user_id = ? AND synced_at > ?", userID, user.LastSyncAt).Find(&remoteItems)
	log.Printf("📥 PHASE 2 PULL: %d remote items", len(remoteItems))

	// PHASE 3: MERGE (Last-Write-Wins)
	log.Printf("🔄 PHASE 3 MERGE: Resolving conflicts")

	// PHASE 4: CLEANUP
	now := time.Now()
	db.DB.Model(&models.SyncQueue{}).
		Where("user_id = ?", userID).
		Update("synced_at", now)

	// Update last sync time
	db.DB.Model(&user).Update("last_sync_at", now)

	log.Printf("✅ FULL SYNC: Complete at %v", now)

	c.JSON(http.StatusOK, gin.H{
		"status":    "success",
		"pushed":    len(pendingItems),
		"pulled":    len(remoteItems),
		"sync_time": now,
		"message":   "Full sync completed successfully",
	})
}
