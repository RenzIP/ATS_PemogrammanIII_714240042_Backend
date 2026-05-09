package repository

import (
	"strings"

	"ats-freelance-backend/model"
	"gorm.io/gorm"
)

func GetAllKlien(params ListParams) ([]model.Klien, int64, error) {
	db, err := db()
	if err != nil {
		return nil, 0, err
	}

	params = normalizeListParams(params)
	query := db.Model(&model.Klien{})
	if params.Search != "" {
		term := "%" + params.Search + "%"
		query = query.Where("nama ILIKE ? OR email ILIKE ? OR alamat ILIKE ?", term, term, term)
	}
	query = applySort(query, params.Sort, map[string]string{
		"id": "id", "nama": "nama", "email": "email", "created_at": "created_at",
	}, "created_at desc")

	var data []model.Klien
	total, err := paginate(query, params, &data)
	return data, total, err
}

func GetKlienByID(id uint) (*model.Klien, error) {
	db, err := db()
	if err != nil {
		return nil, err
	}
	var data model.Klien
	err = firstOrNotFound(db.Preload("Proyek").First(&data, id))
	return &data, err
}

func InsertKlien(data *model.Klien) (*model.Klien, error) {
	db, err := db()
	if err != nil {
		return nil, err
	}
	data.Email = strings.ToLower(strings.TrimSpace(data.Email))
	return data, db.Create(data).Error
}

func UpdateKlien(id uint, payload *model.Klien) (*model.Klien, error) {
	db, err := db()
	if err != nil {
		return nil, err
	}

	var data model.Klien
	if err := db.First(&data, id).Error; err != nil {
		return nil, err
	}
	data.Nama = strings.TrimSpace(payload.Nama)
	data.Email = strings.ToLower(strings.TrimSpace(payload.Email))
	data.Telepon = strings.TrimSpace(payload.Telepon)
	data.Alamat = strings.TrimSpace(payload.Alamat)

	if err := db.Save(&data).Error; err != nil {
		return nil, err
	}
	return &data, nil
}

func DeleteKlien(id uint) error {
	db, err := db()
	if err != nil {
		return err
	}
	result := db.Delete(&model.Klien{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func KlienEmailExists(email string, excludeID *uint) (bool, error) {
	db, err := db()
	if err != nil {
		return false, err
	}
	var count int64
	query := db.Model(&model.Klien{}).Where("lower(email) = lower(?)", strings.TrimSpace(email))
	if excludeID != nil {
		query = query.Where("id <> ?", *excludeID)
	}
	if err := query.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func KlienExists(id uint) (bool, error) {
	db, err := db()
	if err != nil {
		return false, err
	}
	var count int64
	err = db.Model(&model.Klien{}).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}
