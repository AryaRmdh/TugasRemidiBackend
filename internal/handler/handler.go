package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"tiket-acara/internal/model"
	"tiket-acara/internal/service"
)

type Handler struct {
		svc *service.BookingService
	}

func New(svc *service.BookingService) *Handler {
	return &Handler{svc: svc}
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w,status, map[string]string{"error": msg})
}

func (h *Handler) ListEvents(w http.ResponseWriter, r *http.Request) {
	events, err := h.svc.ListEvents(r.Context())
	if err != nil{
		log.Println("ListEvents:", err)
		writeError(w, http.StatusInternalServerError, "kesalahan server")
		return
	}
	writeJSON(w, http.StatusOK, events)
}

func (h *Handler) CreateBooking(w http.ResponseWriter, r *http.Request) {
	var req model.CreateBookingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil{
		writeError(w, http.StatusBadRequest, "body JSON tidak valid")
		return
	}

	booking, err := h.svc.CreateBooking(r.Context(), req)
	switch {
	case errors.Is(err, service.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, "event_id, customer_name, dan quantity (> 0) wajib diisi")
	case errors.Is(err, service.ErrEventNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, service.ErrQuotaExceeded):
		writeError(w, http.StatusConflict, err.Error())
	case err != nil:
		log.Println("CreateBooking:", err) 
		writeError(w, http.StatusInternalServerError, "kesalahan server")
	default:
		writeJSON(w, http.StatusCreated, booking)	
	}
}

func (h *Handler) GetBooking(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "id harus berupa angka positif")
		return
	}

	booking, err := h.svc.GetBooking(r.Context(), id)
	switch {
	case errors.Is(err, service.ErrBookingNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case err != nil :
		log.Println("GetBooking:", err)
		writeError(w, http.StatusInternalServerError, "kesalahan server")
	default:
		writeJSON(w, http.StatusOK, booking)
	}
}