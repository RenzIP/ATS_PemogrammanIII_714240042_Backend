package repository

import (
	"ats-freelance-backend/model"
	"gorm.io/gorm"
)

func GetAllProyek(params ListParams) ([]model.Proyek, int64, error) {
	db, err := db()
	if err != nil {
		return nil, 0, err
	}

	params = normalizeListParams(params)
	query := db.Model(&model.Proyek{}).Preload("Klien").Preload("Freelancer")
	if params.Search != "" {
		term := "%" + params.Search + "%"
		query = query.Where("judul ILIKE ? OR deskripsi ILIKE ?", term, term)
	}
	if params.Status != "" {
		query = query.Where("status = ?", params.Status)
	}
	if params.KlienID != nil {
		query = query.Where("klien_id = ?", *params.KlienID)
	}
	if params.FreelancerID != nil {
		query = query.Where("freelancer_id = ?", *params.FreelancerID)
	}
	query = applySort(query, params.Sort, map[string]string{
		"id": "id", "judul": "judul", "budget": "budget", "status": "status", "created_at": "created_at",
	}, "created_at desc")

	var data []model.Proyek
	total, err := paginate(query, params, &data)
	return data, total, err
}

func GetProyekByID(id uint) (*model.Proyek, error) {
	db, err := db()
	if err != nil {
		return nil, err
	}
	var data model.Proyek
	err = firstOrNotFound(db.Preload("Klien").Preload("Freelancer").Preload("Pembayaran").First(&data, id))
	return &data, err
}

func InsertProyek(data *model.Proyek) (*model.Proyek, error) {
	db, err := db()
	if err != nil {
		return nil, err
	}
	if err := db.Create(data).Error; err != nil {
		return nil, err
	}
	return GetProyekByID(data.ID)
}

func UpdateProyek(id uint, payload *model.Proyek) (*model.Proyek, error) {
	db, err := db()
	if err != nil {
		return nil, err
	}
	var data model.Proyek
	if err := db.First(&data, id).Error; err != nil {
		return nil, err
	}

	data.Judul = payload.Judul
	data.Deskripsi = payload.Deskripsi
	data.KlienID = payload.KlienID
	data.FreelancerID = payload.FreelancerID
	data.Budget = payload.Budget
	data.Status = payload.Status
	data.StartedAt = payload.StartedAt
	data.EndedAt = payload.EndedAt

	if err := db.Save(&data).Error; err != nil {
		return nil, err
	}
	return GetProyekByID(data.ID)
}

func DeleteProyek(id uint) error {
	db, err := db()
	if err != nil {
		return err
	}
	result := db.Delete(&model.Proyek{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func ProyekExists(id uint) (bool, error) {
	db, err := db()
	if err != nil {
		return false, err
	}
	var count int64
	err = db.Model(&model.Proyek{}).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}
