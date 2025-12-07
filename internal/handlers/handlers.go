package handlers

import (
	"em/internal/storage"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

type Subscription struct {
	ID          int    `json:"id"`
	ServiceName string `json:"service_name"`
	Price       int    `json:"price"`
	UserId      string `json:"user_id"`
	StartDate   string `json:"start_date"`
}

func PostSubscription(s *storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var sub struct {
			ServiceName string `json:"service_name"`
			Price       int    `json:"price"`
			UserId      string `json:"user_id"`
			StartDate   string `json:"start_date"`
		}
		if err := json.NewDecoder(r.Body).Decode(&sub); err != nil {
			http.Error(w, "Некорректный JSON", http.StatusBadRequest)
			return
		}
		defer r.Body.Close()
		_, err := s.Pool.Exec(r.Context(), `
		INSERT INTO subscriptions (service_name, price, user_id, start_date) VALUES ($1, $2, $3, $4)
		`, sub.ServiceName, sub.Price, sub.UserId, sub.StartDate)
		if err != nil {
			http.Error(w, "Ошибка при добавлении записи о подписке", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusCreated)

	}
}

func GetSubscription(s *storage.Storage) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {
		reqId := chi.URLParam(r, "id")
		id, err := strconv.Atoi(reqId)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		var sub Subscription
		result := s.Pool.QueryRow(r.Context(),
			`
	SELECT id, service_name, price, user_id, start_date FROM subscriptions WHERE id = $1;
	`, id)
		err = result.Scan(&sub.ID, &sub.ServiceName, &sub.Price, &sub.UserId, &sub.StartDate)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				http.Error(w, "Подписка не найдена", http.StatusNotFound)
				return
			}
			http.Error(w, "Ошибка чтения из БД", http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(sub)
	}
}

func GetList(s *storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var subs []Subscription
		result, err := s.Pool.Query(r.Context(),
			`
		SELECT id, service_name, price, user_id, start_date FROM subscriptions;
		`)
		if err != nil {
			http.Error(w, "Ошибка чтения из БД", http.StatusInternalServerError)
			return
		}
		defer result.Close()
		for result.Next() {
			var sub Subscription
			if err := result.Scan(&sub.ID, &sub.ServiceName, &sub.Price, &sub.UserId, &sub.StartDate); err != nil {
				http.Error(w, "Ошибка чтения данных", http.StatusInternalServerError)
				return
			}
			subs = append(subs, sub)
		}
		json.NewEncoder(w).Encode(subs)
	}
}

func DeleteSubscription(s *storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		reqId := chi.URLParam(r, "id")
		id, err := strconv.Atoi(reqId)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		result, err := s.Pool.Exec(r.Context(),
			`
	DELETE FROM subscriptions WHERE id = $1;
	`, id)

		if err != nil {
			http.Error(w, "Не удалось удалить подписку", http.StatusInternalServerError)
			return
		}

		if rows := result.RowsAffected(); rows == 0 {
			http.Error(w, "Не удалось найти подписку", http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
}

func GetTotal(s *storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := r.URL.Query().Get("user_id")
		serviceName := r.URL.Query().Get("service_name")
		start := r.URL.Query().Get("start")
		end := r.URL.Query().Get("end")

		if userID == "" || start == "" || end == "" {
			http.Error(w, "Обязательные параметры: user_id, start, end", http.StatusBadRequest)
			return
		}

		var total int

		query := `
			SELECT COALESCE(SUM(price),0)
			FROM subscriptions
			WHERE user_id = $1 AND start_date >= $2 AND start_date <= $3
		`
		args := []interface{}{userID, start, end}

		if serviceName != "" {
			query += " AND service_name = $4"
			args = append(args, serviceName)
		}

		err := s.Pool.QueryRow(r.Context(), query, args...).Scan(&total)
		if err != nil {
			http.Error(w, "Ошибка чтения из БД", http.StatusInternalServerError)
			return
		}

		json.NewEncoder(w).Encode(map[string]int{"total": total})

	}
}
