package handlers

import (
    "context"
    "encoding/csv"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "os"
    "path/filepath"
    "strconv"
    "strings"
    "sync"
    "time"

    "github.com/golang-jwt/jwt/v5"
    "github.com/gorilla/mux"
    "golang.org/x/crypto/bcrypt"
    "gorm.io/gorm"

    "final_studcase_backend/internal/models"
)

type Config struct {
    Port string
    JWTSecret string
    DBPath string
    UploadsDir string
    WebhookSecret string
}

func LoadConfigFromEnv() Config {
    c := Config{
        Port: getenv("PORT","3000"),
        JWTSecret: getenv("APP_JWT_SECRET","verysecret"),
        DBPath: getenv("DB_PATH","data/studcase.db"),
        UploadsDir: getenv("UPLOADS_DIR","data/uploads"),
        WebhookSecret: getenv("WEBHOOK_SECRET","webhook_secret"),
    }
    return c
}

func getenv(k, d string) string {
    v := os.Getenv(k)
    if v == "" { return d }
    return v
}

// Health
func Health(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) }

// auth/middleware helpers
type ctxKey string

func authMiddleware(gdb *gorm.DB, next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request){
        tokenStr := ""
        auth := r.Header.Get("Authorization")
        if len(auth) > 7 && auth[:7] == "Bearer " { tokenStr = auth[7:] } else { tokenStr = r.URL.Query().Get("access_token") }
        if tokenStr == "" { http.Error(w,"unauthorized",401); return }
        tok, err := jwt.Parse(tokenStr, func(t *jwt.Token)(interface{}, error){ return []byte(LoadConfigFromEnv().JWTSecret), nil })
        if err != nil || !tok.Valid { http.Error(w,"invalid token",401); return }
        claims := tok.Claims.(jwt.MapClaims)
        var uid uint = 0
        switch v := claims["sub"].(type) {
        case float64: uid = uint(v)
        case int64: uid = uint(v)
        case int: uid = uint(v)
        case uint64: uid = uint(v)
        }
        role := ""
        if rle, ok := claims["role"].(string); ok { role = rle }
        ctx := context.WithValue(r.Context(), ctxKey("user_id"), uid)
        ctx = context.WithValue(ctx, ctxKey("role"), role)
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}

func getUserFromCtx(r *http.Request) (uint, string) {
    uidv := r.Context().Value(ctxKey("user_id"))
    rolev := r.Context().Value(ctxKey("role"))
    var uid uint
    var role string
    if uidv != nil { uid = uidv.(uint) }
    if rolev != nil { role = rolev.(string) }
    return uid, role
}

func roleMiddleware(role string, next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request){
        _, rle := getUserFromCtx(r)
        if rle != role && rle != "superadmin" { http.Error(w,"forbidden",403); return }
        next.ServeHTTP(w,r)
    })
}

// Routes registration
func RegisterAuthRoutes(r *mux.Router, gdb *gorm.DB, cfg Config) {
    r.HandleFunc("/api/auth/register", func(w http.ResponseWriter, r *http.Request){
        var req struct{ Email, Password, FullName, Avatar string }
        if err := json.NewDecoder(r.Body).Decode(&req); err != nil { http.Error(w,"bad json",400); return }
        req.Email = strings.ToLower(strings.TrimSpace(req.Email))
        if !strings.Contains(req.Email,"@") || len(req.Password) < 6 { http.Error(w,"validation failed",400); return }
        var ex models.User
        if err := gdb.Where("email = ?", req.Email).First(&ex).Error; err == nil { http.Error(w,"user exists",400); return }
        hash, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
        u := models.User{Email:req.Email, PasswordHash:string(hash), Role:"student", CreatedAt: time.Now(), UpdatedAt: time.Now()}
        if err := gdb.Create(&u).Error; err != nil { http.Error(w,"db error",500); return }
        p := models.Profile{UserID:u.ID, FullName:req.FullName, Avatar:req.Avatar, CreatedAt: time.Now(), UpdatedAt: time.Now()}
        gdb.Create(&p)
        addAudit(gdb, "system", 0, "register", "user", u.ID, "")
        w.WriteHeader(201); json.NewEncoder(w).Encode(map[string]interface{}{"id": u.ID})
    }).Methods("POST")

    r.HandleFunc("/api/auth/login", func(w http.ResponseWriter, r *http.Request){
        var req struct{ Email, Password string }
        if err := json.NewDecoder(r.Body).Decode(&req); err != nil { http.Error(w,"bad json",400); return }
        var u models.User
        if err := gdb.Where("email = ?", strings.ToLower(strings.TrimSpace(req.Email))).First(&u).Error; err != nil { http.Error(w,"invalid credentials",401); return }
        if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.Password)) != nil { http.Error(w,"invalid credentials",401); return }
        claims := jwt.MapClaims{"sub": u.ID, "role": u.Role, "exp": time.Now().Add(24*time.Hour).Unix()}
        token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
        signed, _ := token.SignedString([]byte(cfg.JWTSecret))
        addAudit(gdb, "user", u.ID, "login", "user", u.ID, "")
        json.NewEncoder(w).Encode(map[string]interface{}{"token": signed, "role": u.Role})
    }).Methods("POST")
}

// Public routes: templates, webhook
func RegisterPublicRoutes(r *mux.Router, gdb *gorm.DB, cfg Config) {
    r.HandleFunc("/api/templates", func(w http.ResponseWriter, r *http.Request){
        var t []models.Template; gdb.Find(&t); json.NewEncoder(w).Encode(t)
    }).Methods("GET")

    r.HandleFunc("/webhook", func(w http.ResponseWriter, r *http.Request){
        var body map[string]interface{}; if err := json.NewDecoder(r.Body).Decode(&body); err != nil { http.Error(w,"bad json",400); return }
        if txt, ok := body["message"].(string); ok {
            parts := strings.SplitN(txt, ":", 2)
            if len(parts) >= 2 {
                content := strings.TrimSpace(parts[1])
                p := strings.SplitN(content, "|", 2)
                typ := strings.TrimSpace(p[0]); text := ""
                if len(p) > 1 { text = strings.TrimSpace(p[1]) }
                rq := models.Request{UserID:0, Type: typ, Text: text, Status: "pending", CreatedAt: time.Now(), UpdatedAt: time.Now()}
                gdb.Create(&rq); addAudit(gdb, "webhook", 0, "create_request", "request", rq.ID, "from webhook"); w.Write([]byte("ok")); return
            }
        }
        w.Write([]byte("ignored"))
    }).Methods("POST")
}

// Protected routes
var subsMux sync.RWMutex
var subsMap = make(map[string]chan string)

func RegisterProtectedRoutes(r *mux.Router, gdb *gorm.DB, cfg Config) {
    // profile GET
    r.Handle("/api/profile", authMiddleware(gdb, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request){
        uid, _ := getUserFromCtx(r)
        var p models.Profile
        if err := gdb.Where("user_id = ?", uid).First(&p).Error; err != nil { http.Error(w,"profile not found",404); return }
        json.NewEncoder(w).Encode(p)
    }))).Methods("GET")

    // profile PUT
    r.Handle("/api/profile", authMiddleware(gdb, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request){
        uid, _ := getUserFromCtx(r)
        var p models.Profile; if err := gdb.Where("user_id = ?", uid).First(&p).Error; err != nil { http.Error(w,"profile not found",404); return }
        var in models.Profile; if err := json.NewDecoder(r.Body).Decode(&in); err != nil { http.Error(w,"bad json",400); return }
        p.FullName = in.FullName; p.StudentID = in.StudentID; p.Faculty = in.Faculty; p.Course = in.Course; p.GroupName = in.GroupName; p.Phone = in.Phone; p.UpdatedAt = time.Now()
        gdb.Save(&p); addAudit(gdb, "user", uid, "edit_profile", "profile", p.ID, ""); json.NewEncoder(w).Encode(p)
    }))).Methods("PUT")

    // create request
    r.Handle("/api/requests", authMiddleware(gdb, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request){
        if r.Method == "POST" {
            var in models.Request; if err := json.NewDecoder(r.Body).Decode(&in); err != nil { http.Error(w,"bad json",400); return }
            uid, _ := getUserFromCtx(r); in.UserID = uid; in.Status = "pending"; in.CreatedAt = time.Now(); in.UpdatedAt = time.Now()
            if err := gdb.Create(&in).Error; err != nil { http.Error(w,"db error",500); return }
            addAudit(gdb, "user", uid, "create_request", "request", in.ID, ""); json.NewEncoder(w).Encode(in); return
        }
        uid, role := getUserFromCtx(r)
        var list []models.Request
        if role == "admin" || role == "superadmin" { gdb.Order("created_at desc").Find(&list) } else { gdb.Where("user_id = ?", uid).Order("created_at desc").Find(&list) }
        json.NewEncoder(w).Encode(list)
    }))).Methods("GET","POST")

    // messages GET/POST simple
    r.Handle("/api/requests/{id}/messages", authMiddleware(gdb, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request){
        vars := mux.Vars(r); idStr := vars["id"]; id, _ := strconv.Atoi(idStr)
        if r.Method == "GET" {
            var msgs []models.Message; gdb.Where("request_id = ?", id).Order("created_at").Find(&msgs); json.NewEncoder(w).Encode(msgs); return
        }
        var in struct{ Text string }; if err := json.NewDecoder(r.Body).Decode(&in); err != nil { http.Error(w,"bad json",400); return }
        uid, _ := getUserFromCtx(r); var u models.User; gdb.First(&u, uid)
        msg := models.Message{RequestID: uint(id), UserID: uid, UserName: u.Email, Text: in.Text, CreatedAt: time.Now()}
        gdb.Create(&msg); addAudit(gdb, "user", uid, "message", "request", uint(id), in.Text)
        // publish to subscribers
        subsMux.RLock()
        for k, ch := range subsMap {
            select { case ch <- fmt.Sprintf("msg:%s", string(in.Text)): default: _ = k }
        }
        subsMux.RUnlock()
        json.NewEncoder(w).Encode(msg)
    }))).Methods("GET","POST")

    // admin list/approve/reject/export
    r.Handle("/api/admin/requests", authMiddleware(gdb, roleMiddleware("admin", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request){
        var list []models.Request; gdb.Order("created_at desc").Find(&list); json.NewEncoder(w).Encode(list)
    })))).Methods("GET")

    r.Handle("/api/admin/requests/{id}/approve", authMiddleware(gdb, roleMiddleware("admin", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request){
        vars := mux.Vars(r); idStr := vars["id"]; id, _ := strconv.Atoi(idStr)
        uid, _ := getUserFromCtx(r); var req models.Request; if err := gdb.First(&req, id).Error; err != nil { http.Error(w,"not found",404); return }
        req.Status = "approved"; gdb.Save(&req); addAudit(gdb, "admin", uid, "approve", "request", req.ID, ""); json.NewEncoder(w).Encode(req)
    })))).Methods("POST")

    r.Handle("/api/admin/requests/{id}/reject", authMiddleware(gdb, roleMiddleware("admin", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request){
        vars := mux.Vars(r); idStr := vars["id"]; id, _ := strconv.Atoi(idStr)
        uid, _ := getUserFromCtx(r); var req models.Request; if err := gdb.First(&req, id).Error; err != nil { http.Error(w,"not found",404); return }
        req.Status = "rejected"; gdb.Save(&req); addAudit(gdb, "admin", uid, "reject", "request", req.ID, ""); json.NewEncoder(w).Encode(req)
    })))).Methods("POST")

    r.Handle("/api/admin/export", authMiddleware(gdb, roleMiddleware("admin", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request){
        var list []models.Request; gdb.Find(&list)
        w.Header().Set("Content-Type","text/csv"); w.Header().Set("Content-Disposition","attachment; filename=\"requests.csv\"")
        cw := csv.NewWriter(w); cw.Write([]string{"id","user_id","type","text","status","admin_comment","created_at"})
        for _, row := range list { cw.Write([]string{ fmt.Sprintf("%d",row.ID), fmt.Sprintf("%d",row.UserID), row.Type, strings.ReplaceAll(row.Text, "\n", " "), row.Status, row.AdminComment, row.CreatedAt.Format(time.RFC3339) }) }
        cw.Flush()
    })))).Methods("GET")

    // SSE: /api/stream subscribe
    r.Handle("/api/stream", authMiddleware(gdb, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request){
        fl, ok := w.(http.Flusher); if !ok { http.Error(w,"streaming unsupported",500); return }
        id := fmt.Sprintf("%d", time.Now().UnixNano())
        ch := make(chan string, 8)
        subsMux.Lock(); subsMap[id] = ch; subsMux.Unlock()
        defer func(){ subsMux.Lock(); delete(subsMap,id); close(ch); subsMux.Unlock() }()
        w.Header().Set("Content-Type","text/event-stream"); w.Header().Set("Cache-Control","no-cache"); w.Header().Set("Connection","keep-alive")
        notify := r.Context().Done()
        for {
            select {
            case <- notify: return
            case msg := <- ch: fmt.Fprintf(w, "data: %s\n\n", msg); fl.Flush()
            case <- time.After(30*time.Second): fmt.Fprintf(w, ":\n\n"); fl.Flush()
            }
        }
    })))).Methods("GET")
}

// audit helper
func addAudit(gdb *gorm.DB, actor string, actorID uint, action, objType string, objID uint, note string) {
    gdb.Create(&models.AuditLog{Actor:actor, ActorID:actorID, Action:action, ObjectType:objType, ObjectID:objID, Note:note, CreatedAt: time.Now()})
}
