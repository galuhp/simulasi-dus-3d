-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS box_models (
    id INT AUTO_INCREMENT PRIMARY KEY,
    code VARCHAR(64) NOT NULL UNIQUE,
    name VARCHAR(128) NOT NULL,
    description TEXT,
    min_p DECIMAL(8,2) NOT NULL DEFAULT 3.00,
    max_p DECIMAL(8,2) NOT NULL DEFAULT 50.00,
    min_l DECIMAL(8,2) NOT NULL DEFAULT 3.00,
    max_l DECIMAL(8,2) NOT NULL DEFAULT 50.00,
    min_t DECIMAL(8,2) NOT NULL DEFAULT 2.00,
    max_t DECIMAL(8,2) NOT NULL DEFAULT 50.00,
    needs_glue BOOLEAN NOT NULL DEFAULT TRUE,
    active BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE IF NOT EXISTS materials (
    id INT AUTO_INCREMENT PRIMARY KEY,
    code VARCHAR(64) NOT NULL UNIQUE,
    name VARCHAR(128) NOT NULL,
    gramasi INT NOT NULL,
    thickness_mm DECIMAL(6,3) NOT NULL DEFAULT 0.400,
    active BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE IF NOT EXISTS plano_sizes (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(64) NOT NULL,
    width_cm DECIMAL(8,2) NOT NULL,
    height_cm DECIMAL(8,2) NOT NULL,
    active BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE IF NOT EXISTS material_plano_prices (
    id INT AUTO_INCREMENT PRIMARY KEY,
    material_id INT NOT NULL,
    plano_id INT NOT NULL,
    price_per_sheet DECIMAL(12,2) NOT NULL,
    UNIQUE KEY uq_mat_plano (material_id, plano_id),
    FOREIGN KEY (material_id) REFERENCES materials(id) ON DELETE CASCADE,
    FOREIGN KEY (plano_id) REFERENCES plano_sizes(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS print_rates (
    id INT AUTO_INCREMENT PRIMARY KEY,
    code VARCHAR(32) NOT NULL UNIQUE,
    name VARCHAR(128) NOT NULL,
    setup_cost DECIMAL(12,2) NOT NULL DEFAULT 0,
    rate_per_sheet DECIMAL(12,2) NOT NULL DEFAULT 0,
    active BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE IF NOT EXISTS finishing_rates (
    id INT AUTO_INCREMENT PRIMARY KEY,
    code VARCHAR(64) NOT NULL UNIQUE,
    name VARCHAR(128) NOT NULL,
    unit_type ENUM('per_sheet', 'per_pcs') NOT NULL DEFAULT 'per_sheet',
    rate DECIMAL(12,2) NOT NULL DEFAULT 0,
    active BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE IF NOT EXISTS pricing_settings (
    id INT PRIMARY KEY,
    margin_pct DECIMAL(6,4) NOT NULL DEFAULT 0.3000,
    waste_pct DECIMAL(6,4) NOT NULL DEFAULT 0.0500,
    gripper_cm DECIMAL(6,2) NOT NULL DEFAULT 1.50,
    kerf_cm DECIMAL(6,2) NOT NULL DEFAULT 0.40,
    die_cut_base_cost DECIMAL(12,2) NOT NULL DEFAULT 350000.00,
    die_cut_rate_per_sheet DECIMAL(12,2) NOT NULL DEFAULT 150.00,
    glue_fold_rate_per_pcs DECIMAL(12,2) NOT NULL DEFAULT 120.00
);

-- Seed data
INSERT INTO box_models (code, name, description, min_p, max_p, min_l, max_l, min_t, max_t, needs_glue) VALUES
('straight_tuck_end', 'Straight Tuck End', 'Dus lipat standar dengan tutup atas dan bawah searah. Cocok untuk kosmetik, obat, dan makanan ringan.', 4.00, 40.00, 3.00, 30.00, 4.00, 45.00, TRUE),
('mailer_box', 'Mailer Box', 'Dus kokoh dengan tutup menyatu dan pengunci depan. Cocok untuk pengiriman e-commerce dan hampers.', 8.00, 45.00, 8.00, 40.00, 3.00, 20.00, FALSE),
('lid_base_box', 'Kotak Tutup-Dasar', 'Kotak dua bagian (tutup dan dasar terpisah) untuk kemasan premium dan kado.', 6.00, 40.00, 6.00, 40.00, 3.00, 25.00, TRUE);

INSERT INTO materials (code, name, gramasi, thickness_mm) VALUES
('ivory_300', 'Ivory 300 gsm', 300, 0.380),
('ivory_350', 'Ivory 350 gsm', 350, 0.450),
('kraft_280', 'Kraft Coklat 280 gsm', 280, 0.360),
('duplek_310', 'Duplek 310 gsm', 310, 0.400);

INSERT INTO plano_sizes (name, width_cm, height_cm) VALUES
('79 x 54.5 cm', 79.00, 54.50),
('109 x 79 cm', 109.00, 79.00);

INSERT INTO material_plano_prices (material_id, plano_id, price_per_sheet) VALUES
(1, 1, 3200.00), (1, 2, 6200.00),
(2, 1, 3800.00), (2, 2, 7400.00),
(3, 1, 2600.00), (3, 2, 5000.00),
(4, 1, 2400.00), (4, 2, 4600.00);

INSERT INTO print_rates (code, name, setup_cost, rate_per_sheet) VALUES
('1/0', '1/0 (1 Warna, 1 Sisi)', 150000.00, 450.00),
('4/0', '4/0 (Full Color, 1 Sisi)', 350000.00, 950.00),
('4/4', '4/4 (Full Color, 2 Sisi)', 650000.00, 1750.00);

INSERT INTO finishing_rates (code, name, unit_type, rate) VALUES
('none', 'Tanpa Finishing', 'per_sheet', 0.00),
('lam_doff', 'Laminasi Doff', 'per_sheet', 1200.00),
('lam_glossy', 'Laminasi Glossy', 'per_sheet', 1100.00),
('spot_uv', 'Spot UV', 'per_sheet', 1800.00);

INSERT INTO pricing_settings (id, margin_pct, waste_pct, gripper_cm, kerf_cm, die_cut_base_cost, die_cut_rate_per_sheet, glue_fold_rate_per_pcs) VALUES
(1, 0.3000, 0.0500, 1.50, 0.40, 350000.00, 150.00, 120.00);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS pricing_settings;
DROP TABLE IF EXISTS finishing_rates;
DROP TABLE IF EXISTS print_rates;
DROP TABLE IF EXISTS material_plano_prices;
DROP TABLE IF EXISTS plano_sizes;
DROP TABLE IF EXISTS materials;
DROP TABLE IF EXISTS box_models;
-- +goose StatementEnd
