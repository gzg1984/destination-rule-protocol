package destinationrules

import (
	"encoding/json"
	"errors"
)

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

type Module interface {
	Metadata() Metadata
	InspectDirectory(root string) (json.RawMessage, error)
	BuildPlan(input PlanInput) (Plan, error)
}

type PosterProvider interface {
	FindPosterFile(moviePath, relativePath string, baseline json.RawMessage) (string, error)
}

type PlanInput struct {
	Root     string
	Baseline json.RawMessage
}

type Plan struct {
	Items []PlanItem
	Notes []string
}

type PlanItem struct {
	Source       string
	CurrentPath  string
	ProposedPath string
	Reason       string
	Status       string
	Actions      []Action
}

type Action struct {
	Type        string
	Title       string
	Details     string
	Source      string
	Destination string
}

var ErrNotFound = errors.New("destination rule resource not found")
