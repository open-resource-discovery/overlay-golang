package model

import (
	"encoding/json"

	"github.com/open-resource-discovery/overlay-golang/internal/common/utils"
)

// OverlayDefinition contains the loaded patch document used by the processors.
// Source: https://open-resource-discovery.org/spec-v1/interfaces/Document.schema.json
type OverlayDefinition struct {
	// Overlay holds the loaded patch document, outside the definition reference.
	Overlay OrdOverlay `json:"-"`
}

func (self OverlayDefinition) String() string {
	return string(utils.First(json.Marshal(self)))
}
