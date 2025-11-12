package common

import (
	"fmt"
	"sync"
	"time"

	"studcase_pkg/models"
	"gorm.io/gorm"
)

var JWTSecret = []byte("dev_secret_change_me")

type SSEClient struct {
	ID   string
	Ch   chan string
	Done chan struct{}
}

var (
	clientsMu sync.Mutex
	clients   = []*SSEClient{}
)

func AddAudit(db *gorm.DB, entity string, entityID uint, action string, actorID uint, comment string) {
	_ = db.Create(&models.AuditLog{
		Entity:    entity,
		EntityID:  entityID,
		Action:    action,
		ActorID:   actorID,
		Comment:   comment,
		CreatedAt: time.Now(),
	})
}

func NotifyAll(userID uint, msg string) {
	clientsMu.Lock()
	defer clientsMu.Unlock()
	target := fmt.Sprintf("%d", userID)
	for _, c := range clients {
		if c == nil {
			continue
		}
		if c.ID == "" || c.ID == target {
			select {
			case c.Ch <- msg:
			default:
			}
		}
	}
}

// RegisterSSE registers and returns the client to allow removal
func RegisterSSE(id string) *SSEClient {
	c := &SSEClient{ID: id, Ch: make(chan string, 10), Done: make(chan struct{})}
	clientsMu.Lock()
	clients = append(clients, c)
	clientsMu.Unlock()
	return c
}

func UnregisterSSE(c *SSEClient) {
	clientsMu.Lock()
	for i, x := range clients {
		if x == c {
			clients = append(clients[:i], clients[i+1:]...)
			break
		}
	}
	clientsMu.Unlock()
}
