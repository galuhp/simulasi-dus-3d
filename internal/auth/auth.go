package auth

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"time"

	"golang.org/x/crypto/bcrypt"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

const SessionCookieName = "dus3d_session"

type User struct {
	ID    int    `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
	Role  string `json:"role"`
}

type ctxKey string

const userCtxKey ctxKey = "user"

func UserFromContext(ctx context.Context) (*User, bool) {
	u, ok := ctx.Value(userCtxKey).(*User)
	return u, ok && u != nil
}

type Service struct {
	DB          *sql.DB
	OAuthConfig *oauth2.Config
}

func NewService(db *sql.DB, clientID, clientSecret, baseURL string) *Service {
	var oauthCfg *oauth2.Config
	if clientID != "" && clientSecret != "" {
		oauthCfg = &oauth2.Config{
			ClientID:     clientID,
			ClientSecret: clientSecret,
			RedirectURL:  baseURL + "/api/auth/google/callback",
			Scopes:       []string{"openid", "email", "profile"},
			Endpoint:     google.Endpoint,
		}
	}
	return &Service{DB: db, OAuthConfig: oauthCfg}
}

func randomToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func (s *Service) createSession(ctx context.Context, userID int) (string, error) {
	tok, err := randomToken()
	if err != nil {
		return "", err
	}
	exp := time.Now().Add(7 * 24 * time.Hour)
	_, err = s.DB.ExecContext(ctx, `INSERT INTO sessions (token, user_id, expires_at) VALUES (?, ?, ?)`, tok, userID, exp)
	return tok, err
}

func setSessionCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   7 * 24 * 3600,
	})
}

func (s *Service) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(SessionCookieName)
		if err == nil && c.Value != "" {
			var u User
			err := s.DB.QueryRowContext(r.Context(), `
				SELECT u.id, u.email, u.name, u.role
				FROM sessions sess
				JOIN users u ON u.id = sess.user_id
				WHERE sess.token = ? AND sess.expires_at > NOW()
			`, c.Value).Scan(&u.ID, &u.Email, &u.Name, &u.Role)
			if err == nil {
				r = r.WithContext(context.WithValue(r.Context(), userCtxKey, &u))
			}
		}
		next.ServeHTTP(w, r)
	})
}

func RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := UserFromContext(r.Context()); !ok {
			http.Error(w, "Silakan login terlebih dahulu", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, ok := UserFromContext(r.Context())
		if !ok || u.Role != "admin" {
			http.Error(w, "Akses khusus admin", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Service) HandleMe(w http.ResponseWriter, r *http.Request) {
	u, ok := UserFromContext(r.Context())
	if !ok {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"user":null}`))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"user": u})
}

func (s *Service) HandleRegister(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Email == "" || len(req.Password) < 6 || req.Name == "" {
		http.Error(w, "Nama, email, dan password (min 6 karakter) wajib diisi", http.StatusBadRequest)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "Gagal memproses password", http.StatusInternalServerError)
		return
	}

	res, err := s.DB.ExecContext(r.Context(), `INSERT INTO users (email, name, password_hash, role) VALUES (?, ?, ?, 'pelanggan')`, req.Email, req.Name, string(hash))
	if err != nil {
		http.Error(w, "Email sudah terdaftar", http.StatusConflict)
		return
	}
	uid, _ := res.LastInsertId()
	tok, err := s.createSession(r.Context(), int(uid))
	if err != nil {
		http.Error(w, "Gagal membuat sesi", http.StatusInternalServerError)
		return
	}
	setSessionCookie(w, tok)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"user": User{ID: int(uid), Email: req.Email, Name: req.Name, Role: "pelanggan"}})
}

func (s *Service) HandleLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Email == "" || req.Password == "" {
		http.Error(w, "Email dan password wajib diisi", http.StatusBadRequest)
		return
	}

	var u User
	var hash sql.NullString
	err := s.DB.QueryRowContext(r.Context(), `SELECT id, email, name, role, password_hash FROM users WHERE email = ?`, req.Email).
		Scan(&u.ID, &u.Email, &u.Name, &u.Role, &hash)
	if err != nil || !hash.Valid || bcrypt.CompareHashAndPassword([]byte(hash.String), []byte(req.Password)) != nil {
		http.Error(w, "Email atau password salah", http.StatusUnauthorized)
		return
	}

	tok, err := s.createSession(r.Context(), u.ID)
	if err != nil {
		http.Error(w, "Gagal membuat sesi", http.StatusInternalServerError)
		return
	}
	setSessionCookie(w, tok)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"user": u})
}

func (s *Service) HandleLogout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(SessionCookieName); err == nil && c.Value != "" {
		_, _ = s.DB.ExecContext(r.Context(), `DELETE FROM sessions WHERE token = ?`, c.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"ok":true}`))
}

func (s *Service) HandleGoogleLogin(w http.ResponseWriter, r *http.Request) {
	if s.OAuthConfig == nil {
		http.Error(w, "Google OAuth belum dikonfigurasi", http.StatusNotImplemented)
		return
	}
	url := s.OAuthConfig.AuthCodeURL("state-dus3d")
	http.Redirect(w, r, url, http.StatusTemporaryRedirect)
}

func (s *Service) HandleGoogleCallback(w http.ResponseWriter, r *http.Request) {
	if s.OAuthConfig == nil {
		http.Error(w, "Google OAuth belum dikonfigurasi", http.StatusNotImplemented)
		return
	}
	code := r.URL.Query().Get("code")
	token, err := s.OAuthConfig.Exchange(r.Context(), code)
	if err != nil {
		http.Error(w, "Gagal verifikasi Google", http.StatusUnauthorized)
		return
	}
	client := s.OAuthConfig.Client(r.Context(), token)
	resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil {
		http.Error(w, "Gagal mengambil profil Google", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	var info struct {
		ID    string `json:"id"`
		Email string `json:"email"`
		Name  string `json:"name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil || info.Email == "" {
		http.Error(w, "Profil Google tidak valid", http.StatusBadRequest)
		return
	}

	var uid int
	err = s.DB.QueryRowContext(r.Context(), `SELECT id FROM users WHERE google_id = ? OR email = ?`, info.ID, info.Email).Scan(&uid)
	if err == sql.ErrNoRows {
		res, err := s.DB.ExecContext(r.Context(), `INSERT INTO users (email, name, google_id, role) VALUES (?, ?, ?, 'pelanggan')`, info.Email, info.Name, info.ID)
		if err != nil {
			http.Error(w, "Gagal menyimpan akun Google", http.StatusInternalServerError)
			return
		}
		lastID, _ := res.LastInsertId()
		uid = int(lastID)
	}

	sessTok, err := s.createSession(r.Context(), uid)
	if err != nil {
		http.Error(w, "Gagal membuat sesi", http.StatusInternalServerError)
		return
	}
	setSessionCookie(w, sessTok)
	http.Redirect(w, r, "/", http.StatusTemporaryRedirect)
}
