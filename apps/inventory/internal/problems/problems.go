// Package problems handles standardized errors in the inventory service
package problems

import (
	"encoding/json"
	"log"
	"net/http"
)

type ProblemJSON struct {
	Type     string `json:"type,omitempty"`
	Title    string `json:"title,omitempty"`
	Status   int    `json:"status,omitempty"`
	Detail   string `json:"detail,omitempty"`
	Instance string `json:"instance,omitempty"`
}

func WriteProblemJSON(w http.ResponseWriter, err error, p ProblemJSON) {
	log.Printf("problem: %v", err)

	response, err := json.Marshal(p)
	if err != nil {
		w.WriteHeader(p.Status)
		w.Write([]byte("failed to send json response"))
		return
	}

	w.Header().Add("Content-Type", "application/problem+json")

	w.WriteHeader(p.Status)
	w.Write(response)
}
