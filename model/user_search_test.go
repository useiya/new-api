package model

import (
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func setupUserSearchTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)

	DB = db
	LOG_DB = db
	require.NoError(t, db.AutoMigrate(&User{}))

	return db
}

func TestSearchUsersFiltersByUserIDWithoutKeywordOr(t *testing.T) {
	db := setupUserSearchTestDB(t)
	userID := 42

	require.NoError(t, db.Create(&User{
		Id:          42,
		Username:    "alpha",
		DisplayName: "Alpha",
		Email:       "alpha@example.com",
		AffCode:     "alpha-code",
		Status:      1,
	}).Error)
	require.NoError(t, db.Create(&User{
		Id:          100,
		Username:    "user-42-name",
		DisplayName: "Keyword 42 Match",
		Email:       "user42@example.com",
		AffCode:     "beta-code",
		Status:      1,
	}).Error)

	users, total, err := SearchUsers("", &userID, "", nil, nil, 0, 20)
	require.NoError(t, err)
	require.EqualValues(t, 1, total)
	require.Len(t, users, 1)
	require.Equal(t, 42, users[0].Id)
}
