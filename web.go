// web.go — local HTTP server on 127.0.0.1:17640 only.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const PortaPadrao = 17640
const Versao = "1.0.0"

func healthJSON() []byte {
	return []byte(`{"ok":true,"agente":"ara1764","porta":17640}`)
}

func handle(method, path string, body []byte) (int, string, []byte) {
	switch {
	case method == "GET" && path == "/":
		return 200, "text/html; charset=utf-8", []byte(PAGE)
	case method == "GET" && path == "/api/health":
		return 200, "application/json", healthJSON()
	case method == "GET" && path == "/api/demo":
		r, _ := Analyze(DemoInput())
		data, _ := json.Marshal(r)
		return 200, "application/json", data
	case method == "POST" && path == "/api/score":
		in, err := ParseInput(body)
		if err != nil {
			data, _ := json.Marshal(map[string]string{"error": err.Error()})
			return 400, "application/json", data
		}
		r, err := Analyze(in)
		if err != nil {
			data, _ := json.Marshal(map[string]string{"error": err.Error()})
			return 400, "application/json", data
		}
		data, _ := json.Marshal(r)
		return 200, "application/json", data
	default:
		return 404, "application/json", []byte(`{"error":"not found"}`)
	}
}

func serve() error {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, req *http.Request) {
		body, _ := io.ReadAll(io.LimitReader(req.Body, 262144))
		status, ctype, payload := handle(req.Method, req.URL.Path, body)
		w.Header().Set("Content-Type", ctype)
		w.WriteHeader(status)
		_, _ = w.Write(payload)
	})
	addr := fmt.Sprintf("127.0.0.1:%d", PortaPadrao)
	fmt.Printf("ARA 1764 Archery Score Lab at http://%s/\n", addr)
	return http.ListenAndServe(addr, mux)
}
