package model

import (
	"encoding/json"

	"github.com/open-resource-discovery/overlay-golang/internal/common/utils"
)

// ResourceDefinition represents an ORD API resource definition file
// (e.g. OpenAPI, AsyncAPI, OData CSDL, MCP/A2A Agent Card).
type ResourceDefinition struct {
	OrdID          string
	Purpose        string
	Content        string
	MediaType      string
	Visibility     string
	DefinitionType string
}

func (self ResourceDefinition) String() string {
	return string(utils.First(json.Marshal(self)))
}
