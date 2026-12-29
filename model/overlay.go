package model

import (
	"encoding/json"

	"github.com/open-resource-discovery/overlay-golang/internal/common/utils"
)

// Overlay contains the ORD resource fields used for matching and applying patches.
// Source: https://open-resource-discovery.org/spec-v1/interfaces/Document.schema.json
type Overlay struct {
	// Visibility: Defines metadata access control - which categories of consumers are allowed to discover and access the resource and its metadata.
	// Required.
	Visibility string `json:"visibility"`
	// Purpose: Optional purpose of the resource definition produced by applying this overlay.
	Purpose string `json:"purpose,omitempty"`
	// Targets: Required explicit selection of the input resource definition patched by the referenced overlay files.
	// Required.
	// Must contain exactly one target.
	Targets []OverlayResourceTarget `json:"targets"`
	// Definitions: List of overlay definition files referenced by this ORD Overlay Resource.
	Definitions []OverlayDefinition `json:"definitions,omitempty"`
}

func (self Overlay) String() string {
	return string(utils.First(json.Marshal(self)))
}
