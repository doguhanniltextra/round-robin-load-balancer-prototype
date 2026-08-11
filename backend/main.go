package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	name := os.Getenv("BACKEND_NAME")
	if name == "" {
		name = "Unknown Backend"
	}
	color := os.Getenv("BACKEND_COLOR")
	if color == "" {
		color = "#4a90d9"
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "9000"
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[%s] %s %s from %s", name, r.Method, r.URL.Path, r.RemoteAddr)

		forwardedFor := r.Header.Get("X-Forwarded-For")
		backendHeader := r.Header.Get("X-Backend-Server")

		html := fmt.Sprintf(`<!DOCTYPE html>
<html lang="tr">
<head>
    <meta charset="UTF-8">
    <title>%s</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body {
            font-family: 'Segoe UI', system-ui, sans-serif;
            background: #0f0f13;
            color: #e0e0e0;
            display: flex;
            justify-content: center;
            align-items: center;
            min-height: 100vh;
        }
        .card {
            background: #1a1a24;
            border: 2px solid %s;
            border-radius: 16px;
            padding: 40px 50px;
            max-width: 600px;
            width: 90%%;
            box-shadow: 0 0 40px %s44;
        }
        .badge {
            display: inline-block;
            background: %s;
            color: #fff;
            font-size: 12px;
            font-weight: 700;
            letter-spacing: 2px;
            padding: 4px 12px;
            border-radius: 20px;
            text-transform: uppercase;
            margin-bottom: 16px;
        }
        h1 { font-size: 2rem; color: %s; margin-bottom: 24px; }
        .info-table { width: 100%%; border-collapse: collapse; }
        .info-table tr td {
            padding: 10px 0;
            border-bottom: 1px solid #2a2a38;
            vertical-align: top;
        }
        .info-table tr:last-child td { border-bottom: none; }
        .label { color: #888; font-size: 0.85rem; width: 160px; }
        .value { color: #e0e0e0; font-family: monospace; font-size: 0.9rem; }
        .value.highlight { color: %s; font-weight: 600; }
        .timestamp { margin-top: 24px; color: #555; font-size: 0.8rem; text-align: right; }
    </style>
</head>
<body>
    <div class="card">
        <div class="badge">Backend Sunucu</div>
        <h1>🖥️ %s</h1>
        <table class="info-table">
            <tr>
                <td class="label">İstek Yolu</td>
                <td class="value highlight">%s %s</td>
            </tr>
            <tr>
                <td class="label">Remote Addr</td>
                <td class="value">%s</td>
            </tr>
            <tr>
                <td class="label">X-Forwarded-For</td>
                <td class="value">%s</td>
            </tr>
            <tr>
                <td class="label">X-Backend-Server</td>
                <td class="value">%s</td>
            </tr>
            <tr>
                <td class="label">Host Header</td>
                <td class="value">%s</td>
            </tr>
        </table>
        <p class="timestamp">%s</p>
    </div>
</body>
</html>`,
			name, color, color, color, color, color,
			name,
			r.Method, r.URL.Path,
			r.RemoteAddr,
			orDefault(forwardedFor, "—"),
			orDefault(backendHeader, "—"),
			r.Host,
			time.Now().Format("2006-01-02 15:04:05"),
		)

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Served-By", name)
		fmt.Fprint(w, html)
	})

	mux.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"status":"ok","server":"%s"}`, name)
	})

	log.Printf("🚀 %s başlatılıyor → :%s", name, port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal(err)
	}
}

func orDefault(s, d string) string {
	if s == "" {
		return d
	}
	return s
}
