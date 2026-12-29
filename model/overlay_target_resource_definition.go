package model

import (
	"encoding/json"
	"github.com/open-resource-discovery/overlay-golang/internal/common/utils"
)

// OverlayTargetResourceDefinition models the corresponding ORD Document schema definition.
// Source: https://open-resource-discovery.org/spec-v1/interfaces/Document.schema.json
type OverlayTargetResourceDefinition struct {
	// Type: Type of the input resource definition, using its resource-definition type vocabulary.
	// Required.
	Type string `json:"type"`
	// MediaType: The [Media Type](https://www.iana.org/assignments/media-types/media-types.xhtml) of the definition serialization format.
	// Required.
	MediaType string `json:"mediaType"`
	// Visibility: Required effective visibility of the input definition, including inheritance from its resource.
	// Required.
	Visibility string `json:"visibility"`
	// Purpose: Optional purpose of the input definition; omit to select a definition without a purpose.
	// Omission selects an input without a purpose; it is not a wildcard.
	Purpose string `json:"purpose,omitempty"`
}

func (self OverlayTargetResourceDefinition) String() string {
	return string(utils.First(json.Marshal(self)))
}
