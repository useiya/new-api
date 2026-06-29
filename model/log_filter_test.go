package model

import (
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestApplyLogTypeFilter(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&Log{}); err != nil {
		t.Fatalf("auto migrate logs: %v", err)
	}

	fixtures := []*Log{
		{Type: LogTypeConsume, UserId: 1, CreatedAt: 1, Content: "consume"},
		{Type: LogTypeError, UserId: 1, CreatedAt: 2, Content: "error"},
		{Type: LogTypeSystem, UserId: 1, CreatedAt: 3, Content: "system"},
	}
	for _, fixture := range fixtures {
		if err := db.Create(fixture).Error; err != nil {
			t.Fatalf("seed log: %v", err)
		}
	}

	tests := []struct {
		name           string
		logType        int
		excludeLogType int
		requestMode    string
		wantCount      int64
	}{
		{
			name:        "request mode includes consume and error",
			requestMode: LogRequestModeRequest,
			wantCount:   2,
		},
		{
			name:        "non request mode excludes consume and error",
			requestMode: LogRequestModeNonRequest,
			wantCount:   1,
		},
		{
			name:        "explicit type overrides request mode",
			logType:     LogTypeSystem,
			requestMode: LogRequestModeRequest,
			wantCount:   1,
		},
		{
			name:           "exclude type overrides request mode",
			excludeLogType: LogTypeSystem,
			requestMode:    LogRequestModeNonRequest,
			wantCount:      2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var count int64
			tx := applyLogTypeFilter(db.Model(&Log{}), tt.logType, tt.excludeLogType, tt.requestMode)
			if err := tx.Count(&count).Error; err != nil {
				t.Fatalf("count logs: %v", err)
			}
			if count != tt.wantCount {
				t.Fatalf("count mismatch: got %d want %d", count, tt.wantCount)
			}
		})
	}
}
