package database_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/shridarpatil/whatomate/internal/database"
	"github.com/shridarpatil/whatomate/internal/models"
	"github.com/shridarpatil/whatomate/test/testutil"
	"github.com/stretchr/testify/require"
)

func TestBoardUpgradeKeepsCustomerCards(t *testing.T) {
	tx := testutil.SetupTestDB(t).Begin()
	require.NoError(t, tx.Error)
	defer tx.Rollback()
	require.NoError(t, tx.Exec("TRUNCATE board_cards").Error)
	require.NoError(t, tx.Exec("ALTER TABLE board_cards ALTER COLUMN contact_id SET NOT NULL, ALTER COLUMN title TYPE varchar(100)").Error)
	contact := uuid.New()
	old := models.BoardCard{BoardID: uuid.New(), OrganizationID: uuid.New(), ContactID: &contact, Stage: "booked", Title: "Original"}
	require.NoError(t, tx.Create(&old).Error)
	require.NoError(t, database.AutoMigrate(tx))
	for i := 0; i < 2; i++ {
		task := models.BoardCard{BoardID: old.BoardID, OrganizationID: old.OrganizationID, Stage: "new", Title: strings.Repeat("a", 200)}
		require.NoError(t, tx.Create(&task).Error)
	}
	var result models.BoardCard
	require.NoError(t, tx.First(&result, "id=?", old.ID).Error)
	require.Equal(t, old.ContactID, result.ContactID)
	require.Equal(t, old.Stage, result.Stage)
	require.Equal(t, old.Title, result.Title)
}
