package service

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"tiket-acara/internal/model"
	"tiket-acara/internal/repository"
)

var (
	ErrInvalidInput		= errors.New("Input tidak valid")
	ErrEventNotFound		= errors.New("acara tidak ditemukan")
	ErrBookingNotFound		= errors.New("booking tidak ditemukan")
	ErrQuotaExceeded	= errors.New("Quota tidak mencukupi")
)

type BookingService struct {
	pool		*pgxpool.Pool
	events		*repository.EventRepository
	bookings 	*repository.BookingRepository
}

func NewBookingService(pool *pgxpool.Pool, e *repository.EventRepository, b *repository.BookingRepository) *BookingService  {
	return &BookingService{pool: pool, events: e, bookings: b}
}

func (s *BookingService) ListEvents(ctx context.Context) ([]model.Event, error){
	return s.events.FindAll(ctx, s.pool)
}

func (s *BookingService) GetBooking(ctx context.Context, id int) (model.Booking, error){
	b, err := s.bookings.FindByID(ctx, s.pool, id)
    if errors.Is(err, pgx.ErrNoRows) {
		return model.Booking{}, ErrBookingNotFound
	}
	return  b, err
}

func (s *BookingService) CreateBooking(ctx context.Context, req model.CreateBookingRequest) (model.Booking, error){
	req.CustomerName = strings.TrimSpace(req.CustomerName)
	if req.EventID <= 0 || req.Quantity <= 0 || req.CustomerName == ""{
		return model.Booking{}, ErrInvalidInput
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return model.Booking{}, err
	}
	defer tx.Rollback(ctx)

	remaining, err := s.events.GetRemainingQuota(ctx, tx, req.EventID)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Booking{}, ErrEventNotFound
	}
	if err != nil {
		return model.Booking{}, err
	}
	if req.Quantity > remaining {
		return model.Booking{}, ErrQuotaExceeded
	}

	if err := s.events.DecreaseQuota(ctx, tx, req.EventID, req.Quantity); err != nil {
		return model.Booking{}, err
	}

	booking := model.Booking{
		EventID: 			req.EventID,
		CustomerName: 		req.CustomerName,
		Quantity: 			req.Quantity,	
	}

	if err := s.bookings.Create(ctx, tx, &booking); err != nil {
		return model.Booking{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return model.Booking{}, err
	}
	return booking, nil
}