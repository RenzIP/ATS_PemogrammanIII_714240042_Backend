package repository

import (
	"time"

	"ats-freelance-backend/model"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

func SeedDemoData() error {
	db, err := db()
	if err != nil {
		return err
	}

	var existing int64
	if err := db.Model(&model.Freelancer{}).Count(&existing).Error; err != nil {
		return err
	}
	if existing > 0 {
		return nil
	}

	freelancers := []model.Freelancer{
		{Nama: "Budi Santoso", Email: "budi@example.com", Telepon: "+628111000001", Skill: "Frontend", RatePerHour: 200000},
		{Nama: "Siti Dewi", Email: "siti@example.com", Telepon: "+628111000002", Skill: "UI/UX", RatePerHour: 180000},
		{Nama: "Raka Pratama", Email: "raka@example.com", Telepon: "+628111000003", Skill: "Backend", RatePerHour: 220000},
		{Nama: "Nadia Putri", Email: "nadia@example.com", Telepon: "+628111000004", Skill: "QA", RatePerHour: 150000},
		{Nama: "Andi Wijaya", Email: "andi@example.com", Telepon: "+628111000005", Skill: "Mobile", RatePerHour: 240000},
		{Nama: "Maya Lestari", Email: "maya@example.com", Telepon: "+628111000006", Skill: "Copywriting", RatePerHour: 120000},
		{Nama: "Fajar Maulana", Email: "fajar@example.com", Telepon: "+628111000007", Skill: "DevOps", RatePerHour: 260000},
		{Nama: "Lina Kartika", Email: "lina@example.com", Telepon: "+628111000008", Skill: "Data Analyst", RatePerHour: 210000},
		{Nama: "Dimas Arya", Email: "dimas@example.com", Telepon: "+628111000009", Skill: "Fullstack", RatePerHour: 250000},
		{Nama: "Tara Amelia", Email: "tara@example.com", Telepon: "+628111000010", Skill: "Brand Designer", RatePerHour: 190000},
	}

	klien := []model.Klien{
		{Nama: "PT Contoh Digital", Email: "admin@contoh.co", Telepon: "+62215000001", Alamat: "Jakarta"},
		{Nama: "Startup Nusantara", Email: "hello@startup.id", Telepon: "+62215000002", Alamat: "Bandung"},
		{Nama: "Retail Maju", Email: "ops@retailmaju.id", Telepon: "+62215000003", Alamat: "Surabaya"},
		{Nama: "Edu Kreatif", Email: "team@edukreatif.id", Telepon: "+62215000004", Alamat: "Yogyakarta"},
		{Nama: "Klinik Sehat", Email: "admin@kliniksehat.id", Telepon: "+62215000005", Alamat: "Semarang"},
		{Nama: "Travel Kita", Email: "project@travelkita.id", Telepon: "+62215000006", Alamat: "Bali"},
		{Nama: "Kopi Lokal", Email: "owner@kopilokal.id", Telepon: "+62215000007", Alamat: "Malang"},
		{Nama: "Legal Pro", Email: "contact@legalpro.id", Telepon: "+62215000008", Alamat: "Jakarta"},
		{Nama: "Finance Hub", Email: "it@financehub.id", Telepon: "+62215000009", Alamat: "Tangerang"},
		{Nama: "Logistik Cepat", Email: "ops@logistikcepat.id", Telepon: "+62215000010", Alamat: "Bekasi"},
	}

	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&freelancers).Error; err != nil {
			return err
		}
		if err := tx.Create(&klien).Error; err != nil {
			return err
		}

		now := time.Now().UTC()
		started := now.AddDate(0, -1, 0)
		ended := now.AddDate(0, 1, 0)
		proyek := []model.Proyek{
			{Judul: "Landing Page Redesign", Deskripsi: "Desain ulang landing page perusahaan", KlienID: klien[0].ID, FreelancerID: &freelancers[0].ID, Budget: 5000000, Status: model.ProjectStatusOngoing, StartedAt: &started},
			{Judul: "Mobile App MVP", Deskripsi: "Pengembangan aplikasi mobile tahap awal", KlienID: klien[1].ID, FreelancerID: &freelancers[4].ID, Budget: 12000000, Status: model.ProjectStatusDraft},
			{Judul: "Branding Kit", Deskripsi: "Pembuatan logo dan brand guideline", KlienID: klien[2].ID, FreelancerID: &freelancers[9].ID, Budget: 2500000, Status: model.ProjectStatusCompleted, StartedAt: &started, EndedAt: &ended},
			{Judul: "Learning Dashboard", Deskripsi: "Dashboard progress belajar", KlienID: klien[3].ID, FreelancerID: &freelancers[8].ID, Budget: 8000000, Status: model.ProjectStatusOngoing, StartedAt: &started},
			{Judul: "Booking System", Deskripsi: "Sistem booking klinik", KlienID: klien[4].ID, FreelancerID: &freelancers[2].ID, Budget: 9000000, Status: model.ProjectStatusOngoing, StartedAt: &started},
			{Judul: "Travel Content Plan", Deskripsi: "Perencanaan konten sosial media", KlienID: klien[5].ID, FreelancerID: &freelancers[5].ID, Budget: 1800000, Status: model.ProjectStatusCompleted, StartedAt: &started, EndedAt: &ended},
			{Judul: "E-commerce Setup", Deskripsi: "Setup katalog dan checkout online", KlienID: klien[6].ID, FreelancerID: &freelancers[8].ID, Budget: 6500000, Status: model.ProjectStatusDraft},
			{Judul: "Legal Website", Deskripsi: "Website profil kantor hukum", KlienID: klien[7].ID, FreelancerID: &freelancers[0].ID, Budget: 4000000, Status: model.ProjectStatusCancelled},
			{Judul: "Finance BI Report", Deskripsi: "Dashboard laporan keuangan", KlienID: klien[8].ID, FreelancerID: &freelancers[7].ID, Budget: 7000000, Status: model.ProjectStatusOngoing, StartedAt: &started},
			{Judul: "Delivery Tracker", Deskripsi: "Sistem pelacakan pengiriman", KlienID: klien[9].ID, FreelancerID: &freelancers[6].ID, Budget: 11000000, Status: model.ProjectStatusDraft},
		}
		if err := tx.Create(&proyek).Error; err != nil {
			return err
		}

		payments := []model.Pembayaran{
			{ProyekID: proyek[0].ID, FreelancerID: freelancers[0].ID, Jumlah: 1000000, Status: model.PaymentStatusPending, Metadata: datatypes.JSON([]byte(`{"note":"down payment"}`))},
			{ProyekID: proyek[1].ID, FreelancerID: freelancers[4].ID, Jumlah: 2000000, Status: model.PaymentStatusPending, Metadata: datatypes.JSON([]byte(`{"note":"initial invoice"}`))},
			{ProyekID: proyek[2].ID, FreelancerID: freelancers[9].ID, Jumlah: 2500000, Status: model.PaymentStatusCompleted, PaidAt: &ended, Metadata: datatypes.JSON([]byte(`{"note":"paid in full"}`))},
			{ProyekID: proyek[3].ID, FreelancerID: freelancers[8].ID, Jumlah: 3000000, Status: model.PaymentStatusCompleted, PaidAt: &ended, Metadata: datatypes.JSON([]byte(`{"note":"milestone 1"}`))},
			{ProyekID: proyek[4].ID, FreelancerID: freelancers[2].ID, Jumlah: 1500000, Status: model.PaymentStatusPending, Metadata: datatypes.JSON([]byte(`{"note":"waiting approval"}`))},
			{ProyekID: proyek[5].ID, FreelancerID: freelancers[5].ID, Jumlah: 1800000, Status: model.PaymentStatusCompleted, PaidAt: &ended, Metadata: datatypes.JSON([]byte(`{"note":"content batch complete"}`))},
			{ProyekID: proyek[6].ID, FreelancerID: freelancers[8].ID, Jumlah: 0, Status: model.PaymentStatusFailed, Metadata: datatypes.JSON([]byte(`{"note":"payment failed"}`))},
			{ProyekID: proyek[7].ID, FreelancerID: freelancers[0].ID, Jumlah: 500000, Status: model.PaymentStatusRefunded, PaidAt: &ended, Metadata: datatypes.JSON([]byte(`{"note":"project cancelled"}`))},
			{ProyekID: proyek[8].ID, FreelancerID: freelancers[7].ID, Jumlah: 2500000, Status: model.PaymentStatusPending, Metadata: datatypes.JSON([]byte(`{"note":"invoice sent"}`))},
			{ProyekID: proyek[9].ID, FreelancerID: freelancers[6].ID, Jumlah: 1000000, Status: model.PaymentStatusPending, Metadata: datatypes.JSON([]byte(`{"note":"scope confirmed"}`))},
		}
		return tx.Create(&payments).Error
	})
}
