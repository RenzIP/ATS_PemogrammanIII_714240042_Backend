INSERT INTO freelancers (nama, email, telepon, skill, rate_per_hour) VALUES
('Budi Santoso', 'budi@example.com', '+628111000001', 'Frontend', 200000),
('Siti Dewi', 'siti@example.com', '+628111000002', 'UI/UX', 180000),
('Raka Pratama', 'raka@example.com', '+628111000003', 'Backend', 220000),
('Nadia Putri', 'nadia@example.com', '+628111000004', 'QA', 150000),
('Andi Wijaya', 'andi@example.com', '+628111000005', 'Mobile', 240000),
('Maya Lestari', 'maya@example.com', '+628111000006', 'Copywriting', 120000),
('Fajar Maulana', 'fajar@example.com', '+628111000007', 'DevOps', 260000),
('Lina Kartika', 'lina@example.com', '+628111000008', 'Data Analyst', 210000),
('Dimas Arya', 'dimas@example.com', '+628111000009', 'Fullstack', 250000),
('Tara Amelia', 'tara@example.com', '+628111000010', 'Brand Designer', 190000)
ON CONFLICT (email) DO NOTHING;

INSERT INTO klien (nama, email, telepon, alamat) VALUES
('PT Contoh Digital', 'admin@contoh.co', '+62215000001', 'Jakarta'),
('Startup Nusantara', 'hello@startup.id', '+62215000002', 'Bandung'),
('Retail Maju', 'ops@retailmaju.id', '+62215000003', 'Surabaya'),
('Edu Kreatif', 'team@edukreatif.id', '+62215000004', 'Yogyakarta'),
('Klinik Sehat', 'admin@kliniksehat.id', '+62215000005', 'Semarang'),
('Travel Kita', 'project@travelkita.id', '+62215000006', 'Bali'),
('Kopi Lokal', 'owner@kopilokal.id', '+62215000007', 'Malang'),
('Legal Pro', 'contact@legalpro.id', '+62215000008', 'Jakarta'),
('Finance Hub', 'it@financehub.id', '+62215000009', 'Tangerang'),
('Logistik Cepat', 'ops@logistikcepat.id', '+62215000010', 'Bekasi')
ON CONFLICT (email) DO NOTHING;

INSERT INTO proyek (judul, deskripsi, klien_id, freelancer_id, budget, status, started_at, ended_at) VALUES
('Landing Page Redesign', 'Desain ulang landing page perusahaan', 1, 1, 5000000, 'ongoing', now() - interval '1 month', NULL),
('Mobile App MVP', 'Pengembangan aplikasi mobile tahap awal', 2, 5, 12000000, 'draft', NULL, NULL),
('Branding Kit', 'Pembuatan logo dan brand guideline', 3, 10, 2500000, 'completed', now() - interval '1 month', now()),
('Learning Dashboard', 'Dashboard progress belajar', 4, 9, 8000000, 'ongoing', now() - interval '1 month', NULL),
('Booking System', 'Sistem booking klinik', 5, 3, 9000000, 'ongoing', now() - interval '1 month', NULL),
('Travel Content Plan', 'Perencanaan konten sosial media', 6, 6, 1800000, 'completed', now() - interval '1 month', now()),
('E-commerce Setup', 'Setup katalog dan checkout online', 7, 9, 6500000, 'draft', NULL, NULL),
('Legal Website', 'Website profil kantor hukum', 8, 1, 4000000, 'cancelled', NULL, NULL),
('Finance BI Report', 'Dashboard laporan keuangan', 9, 8, 7000000, 'ongoing', now() - interval '1 month', NULL),
('Delivery Tracker', 'Sistem pelacakan pengiriman', 10, 7, 11000000, 'draft', NULL, NULL);

INSERT INTO pembayaran (proyek_id, freelancer_id, jumlah, status, metadata, paid_at) VALUES
(1, 1, 1000000, 'pending', '{"note":"down payment"}', NULL),
(2, 5, 2000000, 'pending', '{"note":"initial invoice"}', NULL),
(3, 10, 2500000, 'completed', '{"note":"paid in full"}', now()),
(4, 9, 3000000, 'completed', '{"note":"milestone 1"}', now()),
(5, 3, 1500000, 'pending', '{"note":"waiting approval"}', NULL),
(6, 6, 1800000, 'completed', '{"note":"content batch complete"}', now()),
(7, 9, 0, 'failed', '{"note":"payment failed"}', NULL),
(8, 1, 500000, 'refunded', '{"note":"project cancelled"}', now()),
(9, 8, 2500000, 'pending', '{"note":"invoice sent"}', NULL),
(10, 7, 1000000, 'pending', '{"note":"scope confirmed"}', NULL);