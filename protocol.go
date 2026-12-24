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

	ActionTypeMove            = "move"
	ActionTypeImageCrop       = "image_crop"
	ActionTypeImageResize     = "image_resize"
	ActionTypeImagePad        = "image_pad"
	ActionTypeDeleteDuplicate = "delete_duplicate"

	ImageCropModeCenter    = "center"
	ImageCropModeRectangle = "rectangle"

	ImagePadColorBlack = "black"
	ImagePadColorWhite = "white"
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
	Type           string
	Title          string
	Details        string
	Source         string
	Destination    string
	ImageTransform *ImageTransform
	DuplicateFiles *DuplicateFiles `json:"duplicate_files,omitempty"`
}

// DuplicateFiles identifies the file that must be preserved and the duplicate
// file proposed for deletion.
type DuplicateFiles struct {
	KeepPath   string `json:"keep_path"`
	DeletePath string `json:"delete_path"`
}

// ImageTransform contains parameters for exactly one image action. The action
// Type determines which option must be set.
type ImageTransform struct {
	Crop   *ImageCropOptions   `json:"crop,omitempty"`
	Resize *ImageResizeOptions `json:"resize,omitempty"`
	Pad    *ImagePadOptions    `json:"pad,omitempty"`
}

// ImageCropOptions crops an image without resizing it. Width and Height are
// the crop dimensions. Rectangle mode also uses X and Y from the source
// image's top-left corner; center mode requires X and Y to be zero.
type ImageCropOptions struct {
	Mode   string `json:"mode"`
	X      int    `json:"x,omitempty"`
	Y      int    `json:"y,omitempty"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

// ImageResizeOptions resizes an image to exact dimensions and may change its
// aspect ratio.
type ImageResizeOptions struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

// ImagePadOptions places the full source image centered on a solid-color
// canvas. Canvas dimensions must be at least as large as the source.
type ImagePadOptions struct {
	Width  int    `json:"width"`
	Height int    `json:"height"`
	Color  string `json:"color"`
}

// ErrNotFound indicates that a module does not recognize the requested
// target-relative resource.
var ErrNotFound = errors.New("destination rule resource not found")
