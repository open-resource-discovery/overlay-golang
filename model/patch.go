package model

import (
	"encoding/json"

	"github.com/open-resource-discovery/overlay-golang/internal/common/utils"
)

// Patch is a single patch action applied to the element identified by Selector.
type Patch struct {
	// Action is the patch operation to perform. One of "update", "remove",
	// or "merge". Required.
	Action string `json:"action"`

	// Selector identifies the element in the target to patch. Required.
	Selector *Selector `json:"selector"`

	// Data is the value used by the patch action. Required when Action is
	// "update" or "merge".
	Data any `json:"data,omitempty"`
}

func (self Patch) String() string {
	return string(utils.First(json.Marshal(self)))
}
