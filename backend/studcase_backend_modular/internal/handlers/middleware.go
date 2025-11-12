package handlers

import (
    "context"
    "net/http"

    "github.com/golang-jwt/jwt/v5"
    "gorm.io/gorm"
)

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
