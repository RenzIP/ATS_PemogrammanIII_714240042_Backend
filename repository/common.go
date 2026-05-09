package repository

import (
	"errors"
	"strings"

	"ats-freelance-backend/config"
	"gorm.io/gorm"
)

var ErrDatabaseUnavailable = errors.New("database connection is not available")

type ListParams struct {
	Page         int
	Limit        int
	Search       string
	Status       string
	Sort         string
	KlienID      *uint
	FreelancerID *uint
	ProyekID     *uint
}

func db() (*gorm.DB, error) {
	if !config.HasDB() {
		return nil, ErrDatabaseUnavailable
	}
	return config.GetDB(), nil
}

func normalizeListParams(params ListParams) ListParams {
	if params.Page < 1 {
		params.Page = 1
	}
	if params.Limit < 1 {
		params.Limit = 10
	}
	if params.Limit > 100 {
		params.Limit = 100
	}
	params.Search = strings.TrimSpace(params.Search)
	params.Status = strings.TrimSpace(params.Status)
	params.Sort = strings.TrimSpace(params.Sort)
	return params
}

func paginate(query *gorm.DB, params ListParams, dest interface{}) (int64, error) {
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return 0, err
	}

	offset := (params.Page - 1) * params.Limit
	err := query.Limit(params.Limit).Offset(offset).Find(dest).Error
	return total, err
}

func applySort(query *gorm.DB, sort string, allowed map[string]string, fallback string) *gorm.DB {
	if sort == "" {
		return query.Order(fallback)
	}

	direction := "asc"
	field := sort
	if strings.HasPrefix(sort, "-") {
		direction = "desc"
		field = strings.TrimPrefix(sort, "-")
	}

	column, ok := allowed[field]
	if !ok {
		return query.Order(fallback)
	}
	return query.Order(column + " " + direction)
}

func firstOrNotFound(result *gorm.DB) error {
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return gorm.ErrRecordNotFound
	}
	return result.Error
}
