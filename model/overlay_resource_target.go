package model

import (
	"encoding/json"
	"github.com/open-resource-discovery/overlay-golang/internal/common/utils"
)

// OverlayResourceTarget models the corresponding ORD Document schema definition.
// Source: https://open-resource-discovery.org/spec-v1/interfaces/Document.schema.json
type OverlayResourceTarget struct {
	// OrdID: ORD ID of the resource whose definition is patched.
	// Required.
	OrdID string `json:"ordId"`
	// Required.
	ResourceDefinition OverlayTargetResourceDefinition `json:"resourceDefinition"`
}

func (self OverlayResourceTarget) String() string {
	return string(utils.First(json.Marshal(self)))
}
