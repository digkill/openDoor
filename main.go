package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

type Response struct {
	Open   bool   `json:"open"`
	Reason string `json:"reason,omitempty"`
}

var (
	secretToken string
	port       string
	allowedIPs = []string{""} // или убери проверку IP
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

func checkHandler(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")

	if token == "" || token != secretToken {
		resp := Response{Open: false, Reason: "invalid token"}
		json.NewEncoder(w).Encode(resp)
		log.Printf("Invalid token from %s", r.RemoteAddr)
		return
	}

	// Опционально: проверка IP (если хочешь)
	// clientIP := r.RemoteAddr
	// allowed := false
	// for _, ip := range allowedIPs {
	// 	if strings.HasPrefix(clientIP, ip) {
	// 		allowed = true
	// 		break
	// 	}
	// }
	// if !allowed {
	// 	resp := Response{Open: false, Reason: "ip not allowed"}
	// 	json.NewEncoder(w).Encode(resp)
	// 	return
	// }

	// Можно добавить cooldown (не чаще 1 раза в 10 сек)
	// static var lastOpen time.Time
	// if time.Since(lastOpen) < 10*time.Second {
	// 	resp := Response{Open: false, Reason: "too soon"}
	// 	json.NewEncoder(w).Encode(resp)
	// 	return
	// }
	// lastOpen = time.Now()

	resp := Response{Open: true}
	json.NewEncoder(w).Encode(resp)

	log.Printf("Door opened by %s", r.RemoteAddr)
}

func main() {
	if secretToken == "" {
		log.Fatal("SECRET_TOKEN not set. Add to .env or export SECRET_TOKEN=ваш_секретный_ключ")
	}

	http.HandleFunc("/check", checkHandler)
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "ESP32 Door Opener API. Use /check?token=...")
	})

	log.Printf("Server starting on %s", port)
	log.Fatal(http.ListenAndServe(port, nil))
}
