package repository

import (
	"time"

	"gympass/backend/database"
	"gympass/backend/models"

	"gorm.io/gorm/clause"
)

// MarkQRTokenUsed records a token as consumed. It returns false when the token has
// already been used. The primary key decides, so two scans at the same moment cannot
// both succeed.
func MarkQRTokenUsed(tokenID string, expiresAt time.Time) (bool, error) {
	res := database.DB.Clauses(clause.OnConflict{DoNothing: true}).
		Create(&models.UsedQRToken{TokenID: tokenID, ExpiresAt: expiresAt.UTC()})
	return res.RowsAffected == 1, res.Error
}

// DeleteExpiredQRTokens clears used codes that can no longer be scanned anyway.
func DeleteExpiredQRTokens(now time.Time) error {
	return database.DB.Where("expires_at < ?", now).Delete(&models.UsedQRToken{}).Error
}
