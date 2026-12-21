package entities

import "time"

// EventKind says what a task event records.
type EventKind string

const (
	EventCreated       EventKind = "created"
	EventStatusChanged EventKind = "status_changed"
	EventAssigned      EventKind = "assigned"
)

// Event is one entry of a task's audit trail. ActorID is nil once the acting user was deleted.
type Event struct {
	ID        int64
	TaskID    int64
	ActorID   *int64
	Kind      EventKind
	From      string
	To        string
	CreatedAt time.Time
}
