package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

type Response struct {
	Message string `json:"message"`
	Status  string `json:"status"`
	Time    string `json:"time"`
}

func helloJSONHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Response{
		Message: "Hello World! 👋",
		Status:  "ok",
		Time:    time.Now().Format(time.RFC3339),
	})
}

func helloHTMLHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	html := `<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Hello World 🦄</title>
  <style>
    * { margin: 0; padding: 0; box-sizing: border-box; }
    body {
      min-height: 100vh;
      display: flex;
      align-items: center;
      justify-content: center;
      background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
      font-family: 'Segoe UI', sans-serif;
    }
    .card {
      background: white;
      border-radius: 20px;
      padding: 3rem 4rem;
      text-align: center;
      box-shadow: 0 20px 60px rgba(0,0,0,0.3);
    }
    .emoji { font-size: 5rem; margin-bottom: 1rem; }
    h1 { font-size: 3rem; color: #333; margin-bottom: 0.5rem; }
    p { color: #888; font-size: 1.1rem; margin-bottom: 1.5rem; }
    .badge {
      display: inline-block;
      background: #667eea;
      color: white;
      padding: 0.4rem 1.2rem;
      border-radius: 50px;
      font-size: 0.9rem;
    }
    .time { margin-top: 1.5rem; color: #bbb; font-size: 0.85rem; }
    .api-link { margin-top: 1rem; }
    .api-link a {
      color: #667eea;
      text-decoration: none;
      font-size: 0.9rem;
    }
    .api-link a:hover { text-decoration: underline; }
  </style>
</head>
<body>
  <div class="card">
    <div class="emoji">🦄</div>
    <h1>Hello World!</h1>
    <p>Dibuat dengan Go — by KiloClaw</p>
    <span class="badge">✅ Server Online</span>
    <div class="time">` + time.Now().Format("02 Jan 2006 • 15:04:05 WIB") + `</div>
    <div class="api-link"><a href="/api">/api → JSON endpoint</a></div>
  </div>
</body>
</html>`
	w.Write([]byte(html))
}

func main() {
	http.HandleFunc("/", helloHTMLHandler)
	http.HandleFunc("/api", helloJSONHandler)
	log.Println("🚀 Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
