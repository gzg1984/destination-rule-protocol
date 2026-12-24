// Package destinationrules defines the shared protocol between a destination
// rule module and the service that invokes it.
package destinationrules

import (
	"encoding/json"
	"errors"
)

const (
	PlanItemStatusProposed    = "proposed"
	PlanItemStatusManual      = "manual"
	PlanItemStatusUnsupported = "unsupported"
	PlanItemStatusBlocked     = "blocked"

	ActionTypeMove = "move"
)

// Metadata identifies a rule module and describes the target it supports.
type Metadata struct {
	ID               string
	Version          string
	Name             string
	MediaKind        string
	Consumer         string
	Protocol         string
	LayoutSummary    string
	KnownLimitations []string
}

// Module inspects a destination and proposes reviewable changes without
// applying them.
type Module interface {
	Metadata() Metadata
	InspectDirectory(root string) (json.RawMessage, error)
	BuildPlan(input PlanInput) (Plan, error)
}

// PosterProvider optionally selects a local poster for a target-relative item.
type PosterProvider interface {
	FindPosterFile(moviePath, relativePath string, baseline json.RawMessage) (string, error)
}

// PlanInput provides a target root and the module-owned baseline from an
// earlier inspection.
type PlanInput struct {
	Root     string
	Baseline json.RawMessage
}

// Plan contains review items and explanatory notes proposed by a module.
type Plan struct {
	Items []PlanItem
	Notes []string
}

// PlanItem describes one target item requiring review.
type PlanItem struct {
	Source       string
	CurrentPath  string
	ProposedPath string
	Reason       string
	Status       string
	Actions      []Action
}

// Action is a proposed filesystem operation. The caller must validate and
// approve it before execution.
type Action struct {
	Type        string
	Title       string
	Details     string
	Source      string
	Destination string
}

// ErrNotFound indicates that a module does not recognize the requested
// target-relative resource.
var ErrNotFound = errors.New("destination rule resource not found")
