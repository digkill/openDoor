package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"

	"github.com/joho/godotenv"
)

type Response struct {
	Open   bool   `json:"open"`
	Reason string `json:"reason,omitempty"`
}

var (
	secretToken   string
	port          string
	allowedIPs    = []string{""}
	pendingOpen   bool
	pendingOpenMu sync.Mutex
)

func init() {
	godotenv.Load() // загружает .env в переменные окружения
	secretToken = os.Getenv("SECRET_TOKEN")
	if p := os.Getenv("PORT"); p != "" {
		if p[0] != ':' {
			port = ":" + p
		} else {
			port = p
		}
	} else {
		port = ":8080"
	}
}

func validateToken(token string) bool {
	return token != "" && token == secretToken
}

// GET /check?token=... — ESP32 опрашивает, возвращает open: true только если есть pending
func checkHandler(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	if !validateToken(token) {
		json.NewEncoder(w).Encode(Response{Open: false, Reason: "invalid token"})
		log.Printf("Invalid token from %s", r.RemoteAddr)
		return
	}

	pendingOpenMu.Lock()
	open := pendingOpen
	if pendingOpen {
		pendingOpen = false // одноразово — сбрасываем после выдачи
	}
	pendingOpenMu.Unlock()

	if open {
		log.Printf("Open granted to ESP32 from %s", r.RemoteAddr)
	}
	json.NewEncoder(w).Encode(Response{Open: open})
}

// POST /open?token=... — приложение/пользователь запрашивает открытие (ставит pending)
func openHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost && r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	token := r.URL.Query().Get("token")
	if !validateToken(token) {
		json.NewEncoder(w).Encode(Response{Open: false, Reason: "invalid token"})
		return
	}

	pendingOpenMu.Lock()
	pendingOpen = true
	pendingOpenMu.Unlock()

	log.Printf("Open requested from %s", r.RemoteAddr)
	json.NewEncoder(w).Encode(Response{Open: true})
}

func main() {
	if secretToken == "" {
		log.Fatal("SECRET_TOKEN not set. Add to .env or export SECRET_TOKEN=ваш_секретный_ключ")
	}

	http.HandleFunc("/check", checkHandler)
	http.HandleFunc("/open", openHandler)
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "ESP32 Door Opener API\n\nGET /check?token=... — ESP32 опрашивает\nPOST /open?token=... — запрос на открытие")
	})

	log.Printf("Server starting on %s", port)
	log.Fatal(http.ListenAndServe(port, nil))
}
