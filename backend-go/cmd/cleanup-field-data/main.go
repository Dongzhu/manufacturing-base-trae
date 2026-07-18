package main

import (
	"context"
	"log"

	"github.com/manufacturing-base/backend-go/internal/config"
	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/db"
)

func main() {
	cfg := config.Load()
	database, err := db.Connect(cfg.DBDSN)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	ctx := context.Background()

	log.Println("Cleaning up old field document test data...")

	invalidStatuses := []string{"confirmed", "in_progress", "completed"}
	result := database.WithContext(ctx).
		Where("module_type IN ? AND field_doc_no LIKE 'ASSET-2026-%'", invalidStatuses).
		Delete(&model.FieldDocument{})
	if result.Error != nil {
		log.Printf("Warning: failed to clean old asset data: %v", result.Error)
	} else {
		log.Printf("Deleted %d old asset records with invalid statuses", result.RowsAffected)
	}

	oldPrefixes := []string{"ASSET-2026-00%"}
	for _, prefix := range oldPrefixes {
		result := database.WithContext(ctx).Where("field_doc_no LIKE ?", prefix).Delete(&model.FieldDocument{})
		if result.Error != nil {
			log.Printf("Warning: failed to clean prefix %s: %v", prefix, result.Error)
		} else if result.RowsAffected > 0 {
			log.Printf("Deleted %d records with prefix %s", result.RowsAffected, prefix)
		}
	}

	var count int64
	database.Model(&model.FieldDocument{}).Count(&count)
	log.Printf("Current field_documents count: %d", count)

	log.Println("Cleanup completed")
}
