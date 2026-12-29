[![REUSE status](https://api.reuse.software/badge/github.com/open-resource-discovery/overlay-golang)](https://api.reuse.software/info/github.com/open-resource-discovery/overlay-golang)
[![CI](https://github.com/open-resource-discovery/overlay-golang/actions/workflows/ci.yml/badge.svg)](https://github.com/open-resource-discovery/overlay-golang/actions/workflows/ci.yml)
[![Latest Release](https://img.shields.io/badge/dynamic/json?url=https%3A%2F%2Fapi.github.com%2Frepos%2Fopen-resource-discovery%2Foverlay-golang%2Freleases%2Flatest&query=%24.tag_name&label=Latest%20Release)](https://github.com/open-resource-discovery/overlay-golang/releases/latest)


# ORD Overlay Golang Library

Library for applying [Open Resource Discovery Overlay](https://open-resource-discovery.org/spec-v1/interfaces/OrdOverlay) patches to API resource definition files. It lets you enrich or adapt OpenAPI, OData CSDL/EDMX, CSN, A2A Agent Card, and generic JSON/YAML documents without modifying the original sources.

## Requirements and Setup

Requires Go 1.26 or later.

### Installation

```sh
go get github.com/open-resource-discovery/overlay-golang
```

### Quick start

```go
import (
    "log"

    overlays "github.com/open-resource-discovery/overlay-golang"
    "github.com/open-resource-discovery/overlay-golang/model"
)

definition := model.ResourceDefinition{
    OrdID:          "sap.example:apiResource:CustomerAPI:v1",
    DefinitionType: "openapi-v3",
    MediaType:      "application/json",
    Visibility:     "public",
    Content:        `{"openapi":"3.0.0","info":{"title":"Customer API","version":"1.0.0"},"paths":{"/customers":{"get":{"operationId":"getCustomer","responses":{"200":{"description":"OK"}}}}}}`,
}

overlay := model.Overlay{
    Visibility: "public",
    Purpose:    "ord:ai-enrichment",
    Targets: []model.OverlayResourceTarget{{
        OrdID: definition.OrdID,
        ResourceDefinition: model.OverlayTargetResourceDefinition{
            Type:       definition.DefinitionType,
            MediaType:  definition.MediaType,
            Visibility: definition.Visibility,
        },
    }},
    Definitions: []model.OverlayDefinition{{
        Overlay: model.OrdOverlay{
            Patches: []model.Patch{{
                Action:   "merge",
                Selector: &model.Selector{Operation: "getCustomer"},
                Data:     map[string]any{"x-sap-visibility": "public"},
            }},
        },
    }},
}

if overlays.IsApplicable(overlay, definition) {
    result, err := overlays.Apply(overlay, definition)
    if err != nil {
        log.Fatal(err)
    }
    log.Print(result.Content) // patched document
}
```

`overlays.Apply(overlay, definition)` applies one overlay to one definition and returns a single `model.ResourceDefinition`. All loaded patch files in `overlay.Definitions` are applied in order. The result takes its purpose and visibility from the overlay resource; an omitted output purpose clears the input purpose. The input definition is preserved.

**`overlays.Apply(...)` does not call `overlays.IsApplicable(...)`.** It applies the supplied overlay even when its targets do not match the definition. Callers are responsible for checking applicability before applying, as shown above.

#### Checking applicability without applying

```go
if overlays.IsApplicable(overlay, definition) {
    // overlay targets this definition
}
```

A target matches when its resource ORD ID and input definition type, media type, visibility, and purpose all equal the corresponding definition fields. An omitted input purpose selects a definition without a purpose. `IsApplicable` returns false when there are no targets, and true when at least one target matches. The overlay resource’s output purpose and visibility do not affect input matching.

### Supported document types

The processor is selected automatically from `ResourceDefinition.DefinitionType`, with `MediaType` as fallback:

| DefinitionType | Format | Notes |
|---|---|---|
| `openapi-v2`, `openapi-v3`, `openapi-v3.1+` | JSON or YAML | Structural + operation-level selectors |
| `csdl-json` | JSON | OData CSDL JSON — entity type, complex type, enum, entity set, operation, namespace selectors |
| `edmx` | XML | OData EDMX — annotation-focused; entity type, complex type, enum, entity set, operation selectors |
| `sap-csn-interop-effective-v1` | JSON | SAP CSN Interop — entity type and definition selectors |
| `a2a-agent-card` | JSON | A2A Agent Card — skill (operation) selector |
| *(any)* | `application/json` | Generic JSON — root and JSONPath selectors |
| *(any)* | `application/yaml`, `text/yaml` | Generic YAML — root and JSONPath selectors |

### Overlay model

The models contain only fields used for target selection and patch application. They are partial representations of ORD documents; unrelated metadata is ignored when decoding JSON.

#### ResourceDefinition

Represents the API resource definition file to be patched.

```go
type ResourceDefinition struct {
    OrdID          string
    DefinitionType string // selects the processor; see table above
    MediaType      string // fallback processor selection
    Content        string // raw document text (JSON, YAML, or XML)
    Visibility     string
    Purpose        string
}
```

#### Overlay and OverlayDefinition

An overlay carries target criteria, output metadata, and loaded patch files. Callers must retrieve and parse patch files into `OverlayDefinition.Overlay` before applying; the library does not fetch definition URLs.

```go
type Overlay struct {
    Visibility  string
    Purpose     string
    Targets     []OverlayResourceTarget
    Definitions []OverlayDefinition
}

type OverlayDefinition struct {
    Overlay OrdOverlay // loaded patch document; excluded from JSON
}

type OrdOverlay struct {
    Patches []Patch
}
```

#### OverlayResourceTarget

Identifies the resource and concrete input definition to patch.

```go
type OverlayResourceTarget struct {
    OrdID              string
    ResourceDefinition OverlayTargetResourceDefinition
}

type OverlayTargetResourceDefinition struct {
    Type       string
    MediaType  string
    Visibility string
    Purpose    string // empty selects an input without a purpose
}
```

#### Patch

A single patch operation applied to the element identified by Selector.

```go
type Patch struct {
    Action   string // "merge" | "update" | "remove"
    Selector *Selector
    Data     any    // payload for merge/update; nil-keyed map for targeted remove
}
```

#### Actions

| Action | Behaviour |
|---|---|
| `merge` | Deep-merges `Data` into the selected node. Map keys are merged recursively; arrays are appended. Creates the node if it does not exist. |
| `update` | Fully replaces the selected node with `Data`. |
| `remove` | Deletes the selected node. When `Data` is a `map[string]any` with `nil` values, only those specific keys are deleted from the node rather than the node itself. |

#### `Selector`

Choose one selector form per patch. Some forms combine fields, such as `EntityType` with `PropertyType`, or `Operation` with `Parameter` or `ReturnType`. Concept-level selectors are preferred over `JSONPath` — they are resilient to format changes and document restructuring.

| Field | Targets |
|---|---|
| `Root *bool` | The root of the document (`true` required) |
| `JSONPath string` | Any node addressed by a JSONPath expression (must start with `$`) |
| `Operation string` | An operation by ID: `operationId` (OpenAPI), `skills[].id` (A2A Agent Card), namespace-qualified name (OData) |
| `EntityType string` | OData EntityType by namespace-qualified name, e.g. `"ODataDemo.Product"` |
| `ComplexType string` | OData ComplexType by namespace-qualified name |
| `EnumType string` | OData EnumType by namespace-qualified name |
| `PropertyType string` | Property or enum member by unqualified name — must be combined with `EntityType`, `ComplexType`, or `EnumType` |
| `EntitySet string` | OData EntitySet inside the EntityContainer |
| `Namespace string` | OData schema/namespace element |
| `Operation` + `Parameter string` | A named parameter on the identified operation |
| `Operation` + `ReturnType *bool` | The return type of the identified operation |

> **Note:** `Root` and `JSONPath` selectors are not supported for the `edmx` processor. Use concept-level selectors (EntityType, Operation, etc.) instead.

### Running the tests

Run vet:

```sh
go vet -tags unit,integration ./...
```

Run tests:

```sh
# Run unit tests only
go test -tags unit ./...

# Run integration tests only
go test -tags integration ./...

# Run unit and integration tests together
go test -tags unit,integration ./...
```

## Support, Feedback, Contributing

This project is open to feature requests/suggestions, bug reports etc. via [GitHub issues](https://github.com/open-resource-discovery/overlay-golang/issues). Contribution and feedback are encouraged and always welcome. For more information about how to contribute, the project structure, as well as additional contribution information, see our [Contribution Guidelines](https://github.com/open-resource-discovery/.github/blob/main/CONTRIBUTING.md).

## Security / Disclosure
If you find any bug that may be a security problem, please follow our instructions at [in our security policy](https://github.com/open-resource-discovery/.github/blob/main/SECURITY.md) on how to report it. Please do not create GitHub issues for security-related doubts or problems.

## Code of Conduct

We as members, contributors, and leaders pledge to make participation in our community a harassment-free experience for everyone. By participating in this project, you agree to abide by its [Code of Conduct](https://github.com/open-resource-discovery/.github/blob/main/CODE_OF_CONDUCT.md) at all times.

## Licensing

Copyright 2026 SAP SE or an SAP affiliate company and overlay-golang contributors. Please see our [LICENSE](LICENSE) for copyright and license information. Detailed information including third-party components and their licensing/copyright information is available [via the REUSE tool](https://api.reuse.software/info/github.com/open-resource-discovery/overlay-golang).
