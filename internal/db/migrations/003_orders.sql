-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS orders (
    id INT AUTO_INCREMENT PRIMARY KEY,
    order_number VARCHAR(32) NOT NULL UNIQUE,
    quotation_id INT NOT NULL,
    user_id INT NOT NULL,
    qty INT NOT NULL,
    total_price DECIMAL(14,2) NOT NULL,
    price_per_pcs DECIMAL(14,2) NOT NULL,
    customer_name VARCHAR(128) NOT NULL,
    customer_phone VARCHAR(32) NOT NULL,
    shipping_address TEXT NOT NULL,
    payment_type ENUM('dp', 'lunas') NOT NULL DEFAULT 'dp',
    payment_amount DECIMAL(14,2) NOT NULL,
    payment_proof_path VARCHAR(255) NULL,
    design_file_path VARCHAR(255) NULL,
    status ENUM('menunggu_bayar', 'cek_desain', 'revisi_desain', 'produksi', 'kirim', 'selesai', 'dibatalkan') NOT NULL DEFAULT 'menunggu_bayar',
    revision_note TEXT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (quotation_id) REFERENCES quotations(id),
    FOREIGN KEY (user_id) REFERENCES users(id)
);

CREATE TABLE IF NOT EXISTS order_status_history (
    id INT AUTO_INCREMENT PRIMARY KEY,
    order_id INT NOT NULL,
    status VARCHAR(32) NOT NULL,
    note TEXT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE CASCADE
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS order_status_history;
DROP TABLE IF EXISTS orders;
-- +goose StatementEnd
