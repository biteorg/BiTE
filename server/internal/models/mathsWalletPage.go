package models

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var MathsWalletPageKinds = []string{"WIKI", "WALLET_INFO", "FACTS"}

func IsMathsWalletPageKind(kind string) bool {
	for _, k := range MathsWalletPageKinds {
		if k == kind {
			return true
		}
	}
	return false
}

func (p *MathsWalletPage) BeforeCreate(tx *gorm.DB) error {
	tx.Statement.SetColumn("ID", uuid.New().String())
	return nil
}

// FindBySlug returns the page, or a page with empty ID if none exists.
func (p *MathsWalletPage) FindBySlug(slug string) (MathsWalletPage, error) {
	var page MathsWalletPage
	err := db.Where("slug = ?", slug).First(&page).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return MathsWalletPage{}, nil
	}
	return page, err
}

// FindAll lists pages without their bodies; kind may be "" for all kinds.
func (p *MathsWalletPage) FindAll(kind string) ([]MathsWalletPage, error) {
	var pages []MathsWalletPage
	query := db.Model(&MathsWalletPage{}).
		Select("id", "slug", "kind", "title", "level", "buildsOn",
			"updatedByUserID", "createdAt", "updatedAt").
		Order("level ASC").Order("title ASC")
	if kind != "" {
		query = query.Where("kind = ?", kind)
	}
	err := query.Find(&pages).Error
	return pages, err
}

// Upsert creates the page for this slug, or updates its editable fields.
func (p *MathsWalletPage) Upsert(page MathsWalletPage) (MathsWalletPage, error) {
	existing, err := p.FindBySlug(page.Slug)
	if err != nil {
		return page, err
	}
	if existing.ID == "" {
		err = db.Create(&page).Error
		return page, err
	}
	err = db.Model(&existing).Updates(map[string]interface{}{
		"kind":            page.Kind,
		"title":           page.Title,
		"level":           page.Level,
		"buildsOn":        page.BuildsOn,
		"bodyMarkdown":    page.BodyMarkdown,
		"updatedByUserID": page.UpdatedByUserID,
	}).Error
	if err != nil {
		return existing, err
	}
	return p.FindBySlug(page.Slug)
}
