CREATE TABLE IF NOT EXISTS freelancers (
  id BIGSERIAL PRIMARY KEY,
  nama VARCHAR(255) NOT NULL,
  email VARCHAR(255) NOT NULL UNIQUE,
  telepon VARCHAR(50),
  skill VARCHAR(255),
  rate_per_hour BIGINT NOT NULL DEFAULT 0 CHECK (rate_per_hour >= 0),
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS klien (
  id BIGSERIAL PRIMARY KEY,
  nama VARCHAR(255) NOT NULL,
  email VARCHAR(255) NOT NULL UNIQUE,
  telepon VARCHAR(50),
  alamat TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS proyek (
  id BIGSERIAL PRIMARY KEY,
  judul VARCHAR(255) NOT NULL,
  deskripsi TEXT,
  klien_id BIGINT NOT NULL REFERENCES klien(id) ON DELETE RESTRICT ON UPDATE CASCADE,
  freelancer_id BIGINT NULL REFERENCES freelancers(id) ON DELETE SET NULL ON UPDATE CASCADE,
  budget BIGINT NOT NULL DEFAULT 0 CHECK (budget >= 0),
  status VARCHAR(32) NOT NULL DEFAULT 'draft' CHECK (status IN ('draft','ongoing','completed','cancelled')),
  started_at TIMESTAMPTZ NULL,
  ended_at TIMESTAMPTZ NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS pembayaran (
  id BIGSERIAL PRIMARY KEY,
  proyek_id BIGINT NOT NULL REFERENCES proyek(id) ON DELETE RESTRICT ON UPDATE CASCADE,
  freelancer_id BIGINT NOT NULL REFERENCES freelancers(id) ON DELETE RESTRICT ON UPDATE CASCADE,
  jumlah BIGINT NOT NULL CHECK (jumlah >= 0),
  status VARCHAR(32) NOT NULL CHECK (status IN ('pending','completed','failed','refunded')),
  metadata JSONB NULL,
  paid_at TIMESTAMPTZ NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_proyek_klien_id ON proyek(klien_id);
CREATE INDEX IF NOT EXISTS idx_proyek_freelancer_id ON proyek(freelancer_id);
CREATE INDEX IF NOT EXISTS idx_proyek_status ON proyek(status);
CREATE INDEX IF NOT EXISTS idx_pembayaran_proyek_id ON pembayaran(proyek_id);
CREATE INDEX IF NOT EXISTS idx_pembayaran_freelancer_id ON pembayaran(freelancer_id);
CREATE INDEX IF NOT EXISTS idx_pembayaran_status ON pembayaran(status);
