-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS users (
    id INT AUTO_INCREMENT PRIMARY KEY,
    email VARCHAR(191) NOT NULL UNIQUE,
    name VARCHAR(128) NOT NULL,
    password_hash VARCHAR(255) NULL,
    google_id VARCHAR(128) NULL UNIQUE,
    role ENUM('pelanggan', 'admin') NOT NULL DEFAULT 'pelanggan',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS sessions (
    token VARCHAR(64) PRIMARY KEY,
    user_id INT NOT NULL,
    expires_at DATETIME NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS quotations (
    id INT AUTO_INCREMENT PRIMARY KEY,
    quote_number VARCHAR(32) NOT NULL UNIQUE,
    user_id INT NOT NULL,
    model_code VARCHAR(64) NOT NULL,
    p DECIMAL(8,2) NOT NULL,
    l DECIMAL(8,2) NOT NULL,
    t DECIMAL(8,2) NOT NULL,
    qty INT NOT NULL,
    material_id INT NOT NULL,
    plano_id INT NOT NULL,
    print_rate_id INT NOT NULL,
    finishing_id INT NOT NULL,
    spec_json TEXT NOT NULL,
    tier_prices_json TEXT NOT NULL,
    total_price DECIMAL(14,2) NOT NULL,
    price_per_pcs DECIMAL(14,2) NOT NULL,
    status ENUM('aktif', 'kedaluwarsa', 'dipesan') NOT NULL DEFAULT 'aktif',
    expires_at DATETIME NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS quotations;
DROP TABLE IF EXISTS sessions;
DROP TABLE IF EXISTS users;
-- +goose StatementEnd
