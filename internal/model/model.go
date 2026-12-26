package model

import "time"

type Event struct{
	ID				int			`json:"id"`
	Name			string		`json:"name"`
	Venue			string		`json:"venue"`
	EventDate		time.Time	`json:"event_date"`
	TotalQuota		int			`json:"total_quota"`
	RemainingQuota	int			`json:"remaining_quota"`
}

type Booking struct{
	ID				int			`json:"id"`
	EventID			int			`json:"event_id"`
	CustomerName 	string    	`json:"customer_name"`
	Quantity     	int       	`json:"quantity"`
	CreatedAt    	time.Time	`json:"created_at"`
}

type CreateBookingRequest struct{
	EventID		int			`json:"event_id"`
	CustomerName	string		`json:"customer_name"`
	Quantity		int			`json:"quantity"`
}