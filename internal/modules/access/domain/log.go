package domain

import "time"

// LogAction is what happened to a role assignment.
type LogAction string

const (
	LogAssign LogAction = "assign"
	LogRemove LogAction = "remove"
)

// AssignmentLog is one audit entry: who changed which assignment, and when.
// Assignment is a copy of the assignment as it was assigned or removed.
type AssignmentLog struct {
	ID         string
	Action     LogAction
	Assignment RoleAssignment
	ActorID    string
	At         time.Time
}
