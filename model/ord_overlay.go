package model

import (
	"encoding/json"

	"github.com/open-resource-discovery/overlay-golang/internal/common/utils"
)

// OrdOverlay is the root object of an ORD Overlay document.
// It describes an ordered set of patches to apply to a referenced resource
// definition file (e.g. OpenAPI, AsyncAPI, OData CSDL) without modifying
// the original source.
type OrdOverlay struct {
	// Patches is the ordered sequence of patches to apply. Required; at least
	// one patch must be present. Patches are applied in listed order.
	Patches []Patch `json:"patches"`
}

func (self OrdOverlay) String() string {
	return string(utils.First(json.Marshal(self)))
}
