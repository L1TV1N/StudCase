package handlers

import (
    "encoding/json"
    "fmt"
    "net/http"
    "sync"
    "time"
    "studcase_backend_complete/internal/models"
)

type subscriber struct {
    ch chan string
    id string
}

var subs = struct{ sync.RWMutex; m map[string]subscriber }{m: make(map[string]subscriber)}

func BrokerPublishMessage(msg models.Message) {
    b, _ := json.Marshal(msg)
    subs.RLock()
    for _, s := range subs.m {
        select { case s.ch <- string(b): default: }
    }
    subs.RUnlock()
}

func StreamHandler(w http.ResponseWriter, r *http.Request) {
    fl, ok := w.(http.Flusher)
    if !ok { http.Error(w,"streaming unsupported",500); return }
    id := fmt.Sprintf("%d", time.Now().UnixNano())
    ch := make(chan string, 16)
    subs.Lock()
    subs.m[id] = subscriber{ch: ch, id: id}
    subs.Unlock()
    defer func(){ subs.Lock(); delete(subs.m, id); subs.Unlock() }()

    w.Header().Set("Content-Type","text/event-stream")
    w.Header().Set("Cache-Control","no-cache")
    w.Header().Set("Connection","keep-alive")

    notify := r.Context().Done()
    for {
        select {
        case <- notify:
            return
        case msg := <- ch:
            fmt.Fprintf(w, "data: %s

", msg)
            fl.Flush()
        case <- time.After(30 * time.Second):
            fmt.Fprintf(w, ":

")
            fl.Flush()
        }
    }
}
