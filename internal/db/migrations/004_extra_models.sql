-- +goose Up
-- +goose StatementBegin
INSERT IGNORE INTO box_models (code, name, description, min_p, max_p, min_l, max_l, min_t, max_t, needs_glue) VALUES
('reverse_tuck_end', 'Reverse Tuck End', 'Dus lipat dengan tutup atas dan bawah berlawanan arah, lebih hemat bahan di plano.', 4.00, 40.00, 3.00, 30.00, 4.00, 45.00, TRUE),
('snap_lock_bottom', 'Snap Lock Bottom', 'Dus dengan alas saling mengunci (1-2-3 bottom) untuk beban sedang.', 5.00, 40.00, 5.00, 35.00, 5.00, 45.00, TRUE),
('auto_lock_bottom', 'Auto Lock Bottom', 'Dus dengan alas otomatis terkunci saat dibuka, mempercepat proses packing.', 5.00, 40.00, 5.00, 35.00, 5.00, 45.00, TRUE),
('sleeve_tray', 'Sleeve + Tray', 'Kemasan dua bagian terdiri dari tray dalam dan selongsong luar (sleeve).', 6.00, 40.00, 6.00, 40.00, 2.50, 20.00, TRUE),
('lunch_box', 'Lunch Box', 'Kotak makanan siap saji dengan kuncian samping dan tutup menyatu.', 10.00, 35.00, 8.00, 30.00, 4.00, 15.00, FALSE);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM box_models WHERE code IN ('reverse_tuck_end', 'snap_lock_bottom', 'auto_lock_bottom', 'sleeve_tray', 'lunch_box');
-- +goose StatementEnd
