package models

import "time"

// UsedQRToken remembers a scanned QR code until it expires, so it cannot be scanned twice.
// It lives in the database because several copies of the server may be running.
type UsedQRToken struct {
	TokenID   string    `gorm:"primaryKey;type:varchar(64)"`
	ExpiresAt time.Time `gorm:"not null;index"`
}

func (UsedQRToken) TableName() string {
	return "used_qr_tokens"
}
