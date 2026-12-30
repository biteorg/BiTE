package models

import "time"

// MathsWalletAnnouncement records who has been sent the Maths Wallets launch
// email, so nobody is sent it twice.
type MathsWalletAnnouncement struct {
	UserID string    `gorm:"column:userID;primaryKey" json:"userID"`
	Email  string    `gorm:"column:email;not null" json:"email"`
	SentAt time.Time `gorm:"column:sentAt;not null;index" json:"sentAt"`
}

// AnnouncedUserIDs gives the IDs of everyone already sent the email.
func AnnouncedUserIDs() (map[string]bool, error) {
	var ids []string
	err := db.Model(&MathsWalletAnnouncement{}).Pluck(`"userID"`, &ids).Error
	out := make(map[string]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	return out, err
}

// AnnouncementsSince counts emails sent since t (for the daily limit).
func AnnouncementsSince(t time.Time) (int64, error) {
	var n int64
	err := db.Model(&MathsWalletAnnouncement{}).Where(`"sentAt" >= ?`, t).Count(&n).Error
	return n, err
}

// OldestAnnouncementSince is the earliest send at or after t, if any.
func OldestAnnouncementSince(t time.Time) (*time.Time, error) {
	var row MathsWalletAnnouncement
	res := db.Where(`"sentAt" >= ?`, t).Order(`"sentAt" ASC`).Limit(1).Find(&row)
	if res.Error != nil || res.RowsAffected == 0 {
		return nil, res.Error
	}
	return &row.SentAt, nil
}

// RecordAnnouncement notes that userID was sent the email.
func RecordAnnouncement(userID, email string) error {
	return db.Create(&MathsWalletAnnouncement{UserID: userID, Email: email, SentAt: time.Now()}).Error
}
