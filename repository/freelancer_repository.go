package repository

import (
	"strings"

	"ats-freelance-backend/model"
	"gorm.io/gorm"
)

func GetAllFreelancers(params ListParams) ([]model.Freelancer, int64, error) {
	db, err := db()
	if err != nil {
		return nil, 0, err
	}

	params = normalizeListParams(params)
	query := db.Model(&model.Freelancer{})
	if params.Search != "" {
		term := "%" + params.Search + "%"
		query = query.Where("nama ILIKE ? OR email ILIKE ? OR skill ILIKE ?", term, term, term)
	}
	query = applySort(query, params.Sort, map[string]string{
		"id": "id", "nama": "nama", "email": "email", "rate_per_hour": "rate_per_hour", "created_at": "created_at",
	}, "created_at desc")

	var data []model.Freelancer
	total, err := paginate(query, params, &data)
	return data, total, err
}

func GetFreelancerByID(id uint) (*model.Freelancer, error) {
	db, err := db()
	if err != nil {
		return nil, err
	}
	var data model.Freelancer
	err = firstOrNotFound(db.Preload("Proyek").Preload("Pembayaran").First(&data, id))
	return &data, err
}

func InsertFreelancer(data *model.Freelancer) (*model.Freelancer, error) {
	db, err := db()
	if err != nil {
		return nil, err
	}
	data.Email = strings.ToLower(strings.TrimSpace(data.Email))
	return data, db.Create(data).Error
}

func UpdateFreelancer(id uint, payload *model.Freelancer) (*model.Freelancer, error) {
	db, err := db()
	if err != nil {
		return nil, err
	}

	var data model.Freelancer
	if err := db.First(&data, id).Error; err != nil {
		return nil, err
	}
	data.Nama = strings.TrimSpace(payload.Nama)
	data.Email = strings.ToLower(strings.TrimSpace(payload.Email))
	data.Telepon = strings.TrimSpace(payload.Telepon)
	data.Skill = strings.TrimSpace(payload.Skill)
	data.RatePerHour = payload.RatePerHour

	if err := db.Save(&data).Error; err != nil {
		return nil, err
	}
	return &data, nil
}

func DeleteFreelancer(id uint) error {
	db, err := db()
	if err != nil {
		return err
	}
	result := db.Delete(&model.Freelancer{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func FreelancerEmailExists(email string, excludeID *uint) (bool, error) {
	db, err := db()
	if err != nil {
		return false, err
	}
	var count int64
	query := db.Model(&model.Freelancer{}).Where("lower(email) = lower(?)", strings.TrimSpace(email))
	if excludeID != nil {
		query = query.Where("id <> ?", *excludeID)
	}
	if err := query.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func FreelancerExists(id uint) (bool, error) {
	db, err := db()
	if err != nil {
		return false, err
	}
	var count int64
	err = db.Model(&model.Freelancer{}).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}
