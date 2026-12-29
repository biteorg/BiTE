package models

import (
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// MathsWalletAppDownload counts how often a BHS user downloaded one of the
// Android wallet apps. App is "hub", "seed", "lattice", "hash" or a puzzle
// wallet type's maths, lower case ("caesar", "rsa", ...).
type MathsWalletAppDownload struct {
	UserID    string    `gorm:"column:userID;primaryKey" json:"userID"`
	App       string    `gorm:"column:app;primaryKey" json:"app"`
	Downloads int64     `gorm:"column:downloads;not null;default:0" json:"downloads"`
	FirstAt   time.Time `gorm:"column:firstAt;not null" json:"firstAt"`
	LastAt    time.Time `gorm:"column:lastAt;not null" json:"lastAt"`
}

// RecordAppDownload adds one download of app by userID.
func RecordAppDownload(userID, app string) error {
	now := time.Now()
	return db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "userID"}, {Name: "app"}},
		DoUpdates: clause.Assignments(map[string]interface{}{
			"downloads": gorm.Expr("maths_wallet_app_downloads.downloads + 1"),
			"lastAt":    now,
		}),
	}).Create(&MathsWalletAppDownload{UserID: userID, App: app, Downloads: 1, FirstAt: now, LastAt: now}).Error
}

// AppDownloadStats is one app's download numbers for the admin.
type AppDownloadStats struct {
	App       string `json:"app"`
	People    int64  `json:"people"`
	Downloads int64  `json:"downloads"`
}

// AppDownloads gives each app's numbers, keyed by app.
func AppDownloads() (map[string]AppDownloadStats, error) {
	var rows []AppDownloadStats
	err := db.Raw(`SELECT app, COUNT(*) AS people, COALESCE(SUM(downloads),0) AS downloads
		FROM maths_wallet_app_downloads GROUP BY app`).Scan(&rows).Error
	out := map[string]AppDownloadStats{}
	for _, r := range rows {
		out[r.App] = r
	}
	return out, err
}
