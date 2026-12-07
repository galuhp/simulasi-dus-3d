package upload

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"image/png"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
)

const MaxDesignSize = 50 << 20 // 50 MB
const MaxProofSize = 10 << 20  // 10 MB
const MinPNGWidth = 800
const MinPNGHeight = 800

func randomName(ext string) (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b) + ext, nil
}

// SaveDesignFile memvalidasi magic bytes (PDF/AI/PNG), ukuran maks 50 MB,
// dan resolusi minimum untuk PNG, lalu menyimpan dengan nama acak.
func SaveDesignFile(dir string, fh *multipart.FileHeader) (string, error) {
	if fh.Size > MaxDesignSize {
		return "", errors.New("ukuran file desain maksimal 50 MB")
	}
	f, err := fh.Open()
	if err != nil {
		return "", err
	}
	defer f.Close()

	head := make([]byte, 512)
	n, err := f.Read(head)
	if err != nil && err != io.EOF {
		return "", err
	}
	head = head[:n]

	var ext string
	switch {
	case bytes.HasPrefix(head, []byte("%PDF-")):
		ext = ".pdf"
	case bytes.HasPrefix(head, []byte("\x89PNG\r\n\x1a\n")):
		ext = ".png"
		if _, err := f.Seek(0, io.SeekStart); err != nil {
			return "", err
		}
		cfg, err := png.DecodeConfig(f)
		if err != nil {
			return "", errors.New("file PNG tidak valid")
		}
		if cfg.Width < MinPNGWidth || cfg.Height < MinPNGHeight {
			return "", errors.New("resolusi PNG minimal 800x800 px")
		}
	default:
		return "", errors.New("format file tidak didukung (wajib PDF, AI, atau PNG)")
	}

	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	name, err := randomName(ext)
	if err != nil {
		return "", err
	}
	dstPath := filepath.Join(dir, name)
	dst, err := os.Create(dstPath)
	if err != nil {
		return "", err
	}
	defer dst.Close()

	if _, err := io.Copy(dst, io.LimitReader(f, MaxDesignSize+1)); err != nil {
		return "", err
	}
	return name, nil
}

// SavePaymentProof memvalidasi magic bytes (PNG/JPEG/PDF) dan menyimpan bukti bayar.
func SavePaymentProof(dir string, fh *multipart.FileHeader) (string, error) {
	if fh.Size > MaxProofSize {
		return "", errors.New("ukuran bukti bayar maksimal 10 MB")
	}
	f, err := fh.Open()
	if err != nil {
		return "", err
	}
	defer f.Close()

	head := make([]byte, 16)
	n, err := f.Read(head)
	if err != nil && err != io.EOF {
		return "", err
	}
	head = head[:n]

	var ext string
	switch {
	case bytes.HasPrefix(head, []byte("%PDF-")):
		ext = ".pdf"
	case bytes.HasPrefix(head, []byte("\x89PNG\r\n\x1a\n")):
		ext = ".png"
	case bytes.HasPrefix(head, []byte("\xff\xd8\xff")):
		ext = ".jpg"
	default:
		return "", errors.New("format bukti bayar wajib PNG, JPG, atau PDF")
	}

	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	name, err := randomName(ext)
	if err != nil {
		return "", err
	}
	dst, err := os.Create(filepath.Join(dir, name))
	if err != nil {
		return "", err
	}
	defer dst.Close()

	if _, err := io.Copy(dst, io.LimitReader(f, MaxProofSize+1)); err != nil {
		return "", err
	}
	return name, nil
}
