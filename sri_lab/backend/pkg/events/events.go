package events

import "time"

const (
	BookingCreated      = "booking.created"
	BookingCancelled    = "booking.cancelled"
	ExperimentCompleted = "experiment.completed"
)

type Booking struct {
	BookingID     string    `json:"booking_id"`
	LabID         string    `json:"lab_id"`
	LabName       string    `json:"lab_name"`
	StartTime     time.Time `json:"start_time"`
	EndTime       time.Time `json:"end_time"`
	OwnerUsername string    `json:"owner_username"`
}

type Experiment struct {
	ExperimentID  string `json:"experiment_id"`
	LabID         string `json:"lab_id"`
	Title         string `json:"title"`
	OwnerUsername string `json:"owner_username"`
}

func LabTopic(labID string) string { return "lab:" + labID }
