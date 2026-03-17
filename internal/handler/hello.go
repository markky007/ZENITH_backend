package handler

import (
	"encoding/json"
	"net/http"
)

type Message struct {
	Text string `json:"text"`
}

func HelloHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	msg := Message{Text: "สวัสดีจาก Go Backend (Restructured)!"}
	json.NewEncoder(w).Encode(msg)
}
