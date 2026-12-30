package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Lucioschenkel/seat-reservation-system/apps/inventory/internal/problems"
)

type Seat struct {
	ID     int    `json:"id"`
	Label  string `json:"label"`
	Price  int    `json:"price"`
	Status string `json:"status"`
}

type SeatsDTO struct {
	Seats []Seat `json:"seats"`
}

func newGetSeatsHandler(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query, err := pool.Query(r.Context(), "SELECT id, label, price, status FROM seats ORDER BY id")
		if err != nil {
			problems.WriteProblemJSON(w, fmt.Errorf("failed to query database: %w", err), problems.ProblemJSON{
				Title:  "Internal Server Error",
				Status: http.StatusInternalServerError,
			})
			return
		}

		seats, err := pgx.CollectRows(query, pgx.RowToStructByName[Seat])
		if err != nil {
			problems.WriteProblemJSON(w, fmt.Errorf("failed to collect rows from query: %w", err), problems.ProblemJSON{
				Title:  "Internal Server Error",
				Status: http.StatusInternalServerError,
			})
			return
		}

		dto := SeatsDTO{
			Seats: seats,
		}

		response, err := json.Marshal(dto)
		if err != nil {
			problems.WriteProblemJSON(w, fmt.Errorf("failed to marshal json response: %w", err), problems.ProblemJSON{
				Title:  "Internal Server Error",
				Status: http.StatusInternalServerError,
			})
			return
		}

		w.Header().Add("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write(response)
	}
}
