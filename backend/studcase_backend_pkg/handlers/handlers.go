package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"studcase_pkg/internal/common"
	"studcase_pkg/models"

	"golang.org/x/crypto/bcrypt"
	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/mux"
	"gorm.io/gorm"
)

// simple DTOs (no tags required)
type RegisterReq struct {
	Email     string
	Password  string
	FullName  string
	StudentID string
	Faculty   string
	Course    int
}

type LoginReq struct {
	Email    string
	Password string
}

// RegisterHandler - registers a new student
func RegisterHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req RegisterReq
		_ = json.NewDecoder(r.Body).Decode(&req)

		req.Email = strings.TrimSpace(strings.ToLower(req.Email))
		if !strings.Contains(req.Email, "@") || len(req.Password) < 6 {
			http.Error(w, "validation failed", http.StatusBadRequest)
			return
		}

		hashed, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		user := models.User{
			Email:        req.Email,
			PasswordHash: string(hashed),
			Role:         "student",
			IsConfirmed:  true,
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}
		if err := db.Create(&user).Error; err != nil {
			http.Error(w, "user exists", http.StatusBadRequest)
			return
		}

		prof := models.Profile{
			UserID:    user.ID,
			FullName:  req.FullName,
			StudentID: req.StudentID,
			Faculty:   req.Faculty,
			Course:    req.Course,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		_ = db.Create(&prof)

		common.AddAudit(db, "user", user.ID, "register", user.ID, "")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"id": user.ID})
	}
}

// LoginHandler - returns JWT
func LoginHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req LoginReq
		_ = json.NewDecoder(r.Body).Decode(&req)

		var u models.User
		if err := db.Where("email = ?", strings.ToLower(strings.TrimSpace(req.Email))).First(&u).Error; err != nil {
			http.Error(w, "invalid credentials", http.StatusUnauthorized)
			return
		}

		if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.Password)) != nil {
			http.Error(w, "invalid credentials", http.StatusUnauthorized)
			return
		}

		claims := jwt.MapClaims{"sub": u.ID, "role": u.Role, "exp": time.Now().Add(24 * time.Hour).Unix()}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		signed, _ := token.SignedString(common.JWTSecret)

		common.AddAudit(db, "user", u.ID, "login", u.ID, "")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"token": signed, "role": u.Role})
	}
}

// Profile handlers

func GetProfileHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uid, _ := r.Context().Value("user_id").(uint)
		var p models.Profile
		if err := db.Where("user_id = ?", uid).First(&p).Error; err != nil {
			_ = json.NewEncoder(w).Encode(models.Profile{})
			return
		}
		_ = json.NewEncoder(w).Encode(p)
	}
}

func UpdateProfileHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uid, _ := r.Context().Value("user_id").(uint)
		var body models.Profile
		_ = json.NewDecoder(r.Body).Decode(&body)

		var p models.Profile
		if err := db.Where("user_id = ?", uid).First(&p).Error; err != nil {
			body.UserID = uid
			body.CreatedAt = time.Now()
			body.UpdatedAt = time.Now()
			_ = db.Create(&body)
			common.AddAudit(db, "profile", body.ID, "create", uid, "")
			_ = json.NewEncoder(w).Encode(body)
			return
		}

		p.FullName = body.FullName
		p.StudentID = body.StudentID
		p.Faculty = body.Faculty
		p.Course = body.Course
		p.GroupName = body.GroupName
		p.Phone = body.Phone
		p.Avatar = body.Avatar
		p.Verified = body.Verified
		p.UpdatedAt = time.Now()
		_ = db.Save(&p)
		common.AddAudit(db, "profile", p.ID, "update", uid, "")
		_ = json.NewEncoder(w).Encode(p)
	}
}

// Requests

func DetectType(text string) string {
	l := strings.ToLower(text)
	if strings.Contains(l, "академ") {
		return "Академотпуск"
	}
	if strings.Contains(l, "общеж") {
		return "Общежитие"
	}
	if strings.Contains(l, "справк") {
		return "Справка"
	}
	return "Другое"
}

func CreateRequestHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uid, _ := r.Context().Value("user_id").(uint)
		var req models.RequestModel
		_ = json.NewDecoder(r.Body).Decode(&req)
		if req.Type == "" {
			req.Type = DetectType(req.Text)
		}
		req.UserID = uid
		req.Status = "pending"
		req.CreatedAt = time.Now()
		_ = db.Create(&req)
		common.AddAudit(db, "request", req.ID, "create", uid, "")
		common.NotifyAll(uid, fmt.Sprintf("Ваша заявка #%d создана", req.ID))
		_ = json.NewEncoder(w).Encode(req)
	}
}

func ListRequestsHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uid, _ := r.Context().Value("user_id").(uint)
		role, _ := r.Context().Value("role").(string)
		var reqs []models.RequestModel
		q := db.Order("created_at desc")
		if role == "student" {
			q = q.Where("user_id = ?", uid)
		}
		if st := r.URL.Query().Get("status"); st != "" {
			q = q.Where("status = ?", st)
		}
		_ = q.Find(&reqs)
		_ = json.NewEncoder(w).Encode(reqs)
	}
}

func GetRequestByIDHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		role, _ := r.Context().Value("role").(string)
		uid, _ := r.Context().Value("user_id").(uint)
		vars := mux.Vars(r)
		id, _ := strconv.ParseUint(vars["id"], 10, 64)
		var req models.RequestModel
		if err := db.First(&req, id).Error; err != nil {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		if role == "student" && req.UserID != uid {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		_ = json.NewEncoder(w).Encode(req)
	}
}
