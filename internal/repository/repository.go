package repository

import (
	"context"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

    "tiket-acara/internal/model"
)

type DBTX interface{
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

var (
	_ DBTX = (*pgxpool.Pool)(nil)
	_ DBTX = (pgx.Tx)(nil)
)

type EventRepository struct{}

func NewEventRepository() *EventRepository {return &EventRepository{}}

func (r *EventRepository) FindAll(ctx context.Context, db DBTX) ([]model.Event, error){
	rows, err := db.Query(ctx,`
	SELECT id, name, venue, event_date, total_quota, remaining_quota
	FROM events
	ORDER BY id`)
	
	if err != nil{
		return nil, err
	}
	defer rows.Close()

	events := []model.Event{}
	for rows.Next(){
		var e model.Event
		if err := rows.Scan(&e.ID, &e.Name, &e.Venue, &e.EventDate,&e.TotalQuota, &e.RemainingQuota); err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return events, rows.Err()
}

func (r *EventRepository) GetRemainingQuota(ctx context.Context, db DBTX, eventID int) (int, error){
	var remaining int
	err := db.QueryRow(ctx, `
	SELECT remaining_quota 
	FROM events WHERE id = $1 FOR UPDATE`, eventID,).Scan(&remaining)
	return remaining, err
}
func (r *EventRepository) DecreaseQuota(ctx context.Context, db DBTX, eventID int, qty int) error{
	_, err := db.Exec(ctx, `
	UPDATE events SET remaining_quota = remaining_quota - $1 WHERE id = $2`, qty, eventID)
	return err
}

type BookingRepository struct{}

func NewBookingRepository() *BookingRepository {return &BookingRepository{}}

func (r *BookingRepository) Create(ctx context.Context, db DBTX,  b*model.Booking) error{
	return db.QueryRow(ctx, `
	INSERT INTO bookings (event_id, customer_name, quantity)
	VALUES ($1, $2, $3)
	RETURNING id, created_at`, b.EventID, b.CustomerName, b.Quantity,).Scan(&b.ID, &b.CreatedAt)
}

func (r *BookingRepository) FindByID(ctx context.Context, db DBTX, id int)(model.Booking, error){
	var b model.Booking
	err := db.QueryRow(ctx, `
	SELECT id, event_id, customer_name, quantity, created_at
	FROM bookings
	WHERE id = $1`, id).Scan(&b.ID, &b.EventID, &b.CustomerName, &b.Quantity, &b.CreatedAt)
	return b,err
}


