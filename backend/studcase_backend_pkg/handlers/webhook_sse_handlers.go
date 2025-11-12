package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"

	"studcase_pkg/internal/common"
	"studcase_pkg/models"

	"gorm.io/gorm"
)

type webhookEvent struct {
	UserID  string
	Message string
}

func verifyHMAC(secret string, body []byte, header string) bool {
	if secret == "" || header == "" {
		return true
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	expected := mac.Sum(nil)
	got, err := hex.DecodeString(strings.TrimSpace(header))
	if err != nil {
		return false
	}
	return hmac.Equal(got, expected)
}

func WebhookHandler(db *gorm.DB) http.HandlerFunc {
	secret := os.Getenv("WEBHOOK_SECRET")

	return func(w http.ResponseWriter, r *http.Request) {

		body, _ := io.ReadAll(r.Body)

		if !verifyHMAC(secret, body, r.Header.Get("X-Signature")) {
			http.Error(w, "invalid signature", http.StatusUnauthorized)
			return
		}

		var ev webhookEvent
		if err := json.Unmarshal(body, &ev); err != nil {
			http.Error(w, "bad json", http.StatusBadRequest)
			return
		}

		msg := strings.TrimSpace(ev.Message)
		typ := DetectType(msg)

		go createRequestFromWebhook(db, ev.UserID, typ, msg)

		w.Write([]byte("ok"))
	}
}

func createRequestFromWebhook(db *gorm.DB, userIDStr string, typ string, text string) {
	var uid uint
	if id, err := strconv.ParseUint(userIDStr, 10, 64); err == nil {
		uid = uint(id)
	}

	req := models.RequestModel{
		UserID:    uid,
		Type:      typ,
		Text:      text,
		Status:    "pending",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	_ = db.Create(&req)
	common.AddAudit(db, "request", req.ID, "create_via_webhook", uid, "")
	common.NotifyAll(uid, fmt.Sprintf("Ваша заявка #%d создана", req.ID))
}
