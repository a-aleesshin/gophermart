// Package rest — inbound-адаптер контекста заказов: HTTP-хендлеры
// POST/GET /api/user/orders и перевод доменных ошибок в статусы ответа.
package rest

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
	"github.com/a-aleesshin/gophermart/internal/order/usecase"
	"github.com/a-aleesshin/gophermart/internal/platform/httpserver"
)

type orderUploader interface {
	Handle(
		ctx context.Context,
		actor valueobject.UserID,
		command usecase.UploadOrderCommand,
	) (usecase.UploadOrderResult, error)
}

type orderLister interface {
	Handle(ctx context.Context, actor valueobject.UserID) (usecase.ListOrdersResult, error)
}

// Handler — HTTP-хендлеры контекста заказов.
type Handler struct {
	upload orderUploader
	list   orderLister
}

// NewHandler собирает хендлер поверх юзкейсов загрузки и списка заказов.
func NewHandler(upload orderUploader, list orderLister) Handler {
	return Handler{upload: upload, list: list}
}

// Routes регистрирует маршруты заказов под middleware аутентификации.
func (h Handler) Routes(r chi.Router, authenticate func(http.Handler) http.Handler) {
	r.Group(func(r chi.Router) {
		r.Use(authenticate)

		r.Post("/api/user/orders", h.Upload)
		r.Get("/api/user/orders", h.List)
	})
}

// Upload — POST /api/user/orders
func (h Handler) Upload(w http.ResponseWriter, r *http.Request) {
	actor, ok := httpserver.UserIDFrom(r.Context())
	if !ok {
		writeStatusError(w, http.StatusUnauthorized)

		return
	}

	number, err := decodeNumber(r)
	if err != nil {
		writeError(w, err)

		return
	}

	result, err := h.upload.Handle(r.Context(), actor, usecase.UploadOrderCommand{Number: number})
	if err != nil {
		writeError(w, err)

		return
	}

	// Повторная загрузка своего номера — идемпотентный успех, а не ошибка.
	if result.AlreadyUploaded {
		w.WriteHeader(http.StatusOK)

		return
	}

	w.WriteHeader(http.StatusAccepted)
}

// List — GET /api/user/orders
func (h Handler) List(w http.ResponseWriter, r *http.Request) {
	actor, ok := httpserver.UserIDFrom(r.Context())
	if !ok {
		writeStatusError(w, http.StatusUnauthorized)

		return
	}

	result, err := h.list.Handle(r.Context(), actor)
	if err != nil {
		writeError(w, err)

		return
	}

	if len(result.Orders) == 0 {
		w.WriteHeader(http.StatusNoContent)

		return
	}

	writeOrders(w, result.Orders)
}
