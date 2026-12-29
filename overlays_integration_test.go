//go:build integration

package overlays

import (
	"fmt"
	"testing"

	"github.com/open-resource-discovery/overlay-golang/errors"
	"github.com/open-resource-discovery/overlay-golang/internal/common/testutils"
	"github.com/open-resource-discovery/overlay-golang/internal/common/utils"
	"github.com/open-resource-discovery/overlay-golang/model"
)

// ---- helpers ----------------------------------------------------------------

func targetFor(def model.ResourceDefinition) model.OverlayResourceTarget {
	return model.OverlayResourceTarget{OrdID: def.OrdID, ResourceDefinition: model.OverlayTargetResourceDefinition{
		Type: def.DefinitionType, MediaType: def.MediaType, Visibility: def.Visibility, Purpose: def.Purpose,
	}}
}

// applyOne applies a single overlay and parses the resulting definition.
func applyOne(t *testing.T, def model.ResourceDefinition, overlay model.Overlay) map[string]any {
	t.Helper()
	if len(overlay.Targets) == 0 {
		overlay.Targets = []model.OverlayResourceTarget{targetFor(def)}
	}
	result, err := Apply(overlay, def)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	return testutils.UnmarshalResult[map[string]any](t, def.MediaType, result.Content)
}

// defFor builds a ResourceDefinition from a fixture file and media type.
func defFor(fixturePath, mediaType string) model.ResourceDefinition {
	return model.ResourceDefinition{
		Content:   testutils.LoadFixture(fixturePath),
		MediaType: mediaType,
	}
}

// loadExpected loads and parses a golden-file fixture.
func loadExpected(path string) map[string]any {
	return testutils.UnmarshalFixture[map[string]any](path)
}

// ============================================================================
// IsApplicable — filtering logic
// ============================================================================

func TestIsApplicable_TargetCriteria(t *testing.T) {
	def := model.ResourceDefinition{OrdID: "sap.example:apiResource:Example:v1", DefinitionType: "openapi-v3", MediaType: "application/json", Visibility: "public"}
	tests := []struct {
		name   string
		change func(*model.OverlayResourceTarget)
		want   bool
	}{
		{name: "all criteria match", want: true},
		{name: "ORD ID mismatch", change: func(t *model.OverlayResourceTarget) { t.OrdID = "sap.example:apiResource:Other:v1" }},
		{name: "type mismatch", change: func(t *model.OverlayResourceTarget) { t.ResourceDefinition.Type = "asyncapi-v2" }},
		{name: "media type mismatch", change: func(t *model.OverlayResourceTarget) { t.ResourceDefinition.MediaType = "application/yaml" }},
		{name: "visibility mismatch", change: func(t *model.OverlayResourceTarget) { t.ResourceDefinition.Visibility = "internal" }},
		{name: "purpose mismatch", change: func(t *model.OverlayResourceTarget) { t.ResourceDefinition.Purpose = "ord:ai-enrichment" }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			target := targetFor(def)
			if tc.change != nil {
				tc.change(&target)
			}
			if got := IsApplicable(model.Overlay{Targets: []model.OverlayResourceTarget{target}}, def); got != tc.want {
				t.Errorf("IsApplicable = %v, want %v", got, tc.want)
			}
		})
	}
	if IsApplicable(model.Overlay{}, def) {
		t.Error("overlay without targets must not match")
	}
}

func TestIsApplicable_PurposeSelection(t *testing.T) {
	for _, tc := range []struct {
		name, input, target string
		want                bool
	}{
		{name: "primary input", want: true},
		{name: "omitted purpose excludes enriched input", input: "ord:ai-enrichment"},
		{name: "matching enriched input", input: "ord:ai-enrichment", target: "ord:ai-enrichment", want: true},
		{name: "purpose excludes primary input", target: "ord:ai-enrichment"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			def := model.ResourceDefinition{OrdID: "sap.example:apiResource:Example:v1", DefinitionType: "openapi-v3", MediaType: "application/json", Visibility: "public", Purpose: tc.input}
			target := targetFor(def)
			target.ResourceDefinition.Purpose = tc.target
			overlay := model.Overlay{Purpose: "ord:agent-security-permissions", Visibility: "internal", Targets: []model.OverlayResourceTarget{target}}
			if got := IsApplicable(overlay, def); got != tc.want {
				t.Errorf("IsApplicable = %v, want %v", got, tc.want)
			}
		})
	}
}

// ============================================================================
// Apply — single-overlay behaviour
// ============================================================================

func TestApply_EmptyOverlay_ReturnsOriginalContent(t *testing.T) {
	def := defFor("internal/processor/json/testdata/mcp_server_card.json", "application/json")
	result, err := Apply(model.Overlay{Visibility: "public"}, def)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	testutils.AssertDeepEquals(t,
		testutils.UnmarshalResult[map[string]any](t, def.MediaType, def.Content),
		testutils.UnmarshalResult[map[string]any](t, result.MediaType, result.Content))
}

func TestApply_ApplicabilityCheckedByCaller(t *testing.T) {
	def := model.ResourceDefinition{OrdID: "sap.example:apiResource:Example:v1", MediaType: "application/json", Content: "{}"}
	overlay := testutils.OnePatch("merge", model.Selector{JSONPath: "$"}, map[string]any{"x-applied": true})
	overlay.Targets = []model.OverlayResourceTarget{targetFor(def)}
	overlay.Targets[0].OrdID = "sap.example:apiResource:Other:v1"
	if IsApplicable(overlay, def) {
		t.Fatal("mismatched overlay should not be applicable")
	}
	result, err := Apply(overlay, def)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	doc := testutils.UnmarshalResult[map[string]any](t, result.MediaType, result.Content)
	if doc["x-applied"] != true {
		t.Error("Apply must apply the supplied overlay independently of target selection")
	}
}

func TestApply_SeparateCalls_ProduceIndependentResults(t *testing.T) {
	def := model.ResourceDefinition{MediaType: "application/json", Content: "{}"}
	first := testutils.OnePatch("merge", model.Selector{JSONPath: "$"}, map[string]any{"x-first": true})
	second := testutils.OnePatch("merge", model.Selector{JSONPath: "$"}, map[string]any{"x-second": true})
	for _, tc := range []struct {
		overlay         model.Overlay
		present, absent string
	}{
		{first, "x-first", "x-second"}, {second, "x-second", "x-first"},
	} {
		result, err := Apply(tc.overlay, def)
		if err != nil {
			t.Fatalf("Apply: %v", err)
		}
		doc := testutils.UnmarshalResult[map[string]any](t, result.MediaType, result.Content)
		if doc[tc.present] != true {
			t.Errorf("missing %s", tc.present)
		}
		if _, ok := doc[tc.absent]; ok {
			t.Errorf("unexpected %s from another overlay", tc.absent)
		}
	}
}

func TestApply_InvalidContent_ReturnsFatalError(t *testing.T) {
	result, err := Apply(testutils.NoPatches(), model.ResourceDefinition{MediaType: "application/json", Content: "{invalid"})
	if err == nil {
		t.Fatal("expected invalid content to return an error")
	}
	if err.Severity() != errors.Severity_Fatal {
		t.Errorf("severity = %v, want fatal", err.Severity())
	}
	if result.Content != "" {
		t.Error("panic must not return a successful result")
	}
}

// TestApply_OriginalDefinitionNotMutated verifies that Apply never modifies
// the input ResourceDefinition.
func TestApply_OriginalDefinitionNotMutated(t *testing.T) {
	def := defFor("internal/processor/json/testdata/mcp_server_card.json", "application/json")
	originalContent := def.Content
	od := testutils.OnePatch("merge", model.Selector{Root: utils.Ptr(true)}, map[string]any{"x-applied": true})
	od.Targets = []model.OverlayResourceTarget{targetFor(def)}
	if _, err := Apply(od, def); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if def.Content != originalContent {
		t.Error("Apply must not mutate the original ResourceDefinition content")
	}
}

// TestApply_UnsupportedMediaType_ReturnsError verifies that an unrecognised
// media type surfaces an error rather than panicking.
func TestApply_UnsupportedMediaType_ReturnsError(t *testing.T) {
	def := model.ResourceDefinition{Content: `{}`, MediaType: "application/x-unknown"}
	od := testutils.OnePatch("merge", model.Selector{Root: utils.Ptr(true)}, map[string]any{"x": 1})
	od.Targets = []model.OverlayResourceTarget{targetFor(def)}
	if _, err := Apply(od, def); err == nil {
		t.Error("expected an error for unsupported media type, got nil")
	}
}

// TestApply_UnsupportedSelector_ReturnsError verifies that an unsupported selector
// on a valid processor surfaces an error from proc.Apply rather than panicking.
func TestApply_UnsupportedSelector_ReturnsError(t *testing.T) {
	def := defFor("internal/processor/json/testdata/mcp_server_card.json", "application/json")
	od := testutils.OnePatch("merge", model.Selector{EntityType: "Unsupported"}, map[string]any{"x": 1})
	od.Targets = []model.OverlayResourceTarget{targetFor(def)}
	if _, err := Apply(od, def); err == nil {
		t.Error("expected an error for unsupported selector on JSON processor, got nil")
	}
}

// ============================================================================
// Apply — JSON (MCP server card) processor path
// ============================================================================

// TestApply_JSON_Merge_Root_AddsStateInfo exercises the full dispatch chain
// through the JSON processor with a root merge, comparing against the golden
// file already used by the json package's own integration test.
func TestApply_JSON_Merge_Root_AddsStateInfo(t *testing.T) {
	def := defFor("internal/processor/json/testdata/mcp_server_card.json", "application/json")
	testutils.AssertDeepEquals(
		t,
		loadExpected("internal/processor/json/testdata/integration/merge_root_expected.json"),
		applyOne(t, def, testutils.OnePatch(
			"merge",
			model.Selector{Root: utils.Ptr(true)},
			map[string]any{
				"x-sap-stateInfo": map[string]any{
					"state":           "Active",
					"deprecationDate": "2026-12-31",
				},
			},
		)),
	)
}

// TestApply_JSON_Update_Root_ReplacesEntireDocument verifies full-document
// replacement via the JSON processor path.
func TestApply_JSON_Update_Root_ReplacesEntireDocument(t *testing.T) {
	def := defFor("internal/processor/json/testdata/mcp_server_card.json", "application/json")
	testutils.AssertDeepEquals(
		t,
		loadExpected("internal/processor/json/testdata/integration/update_root_expected.json"),
		applyOne(t, def, testutils.OnePatch(
			"update",
			model.Selector{Root: utils.Ptr(true)},
			map[string]any{"name": "replaced", "version": "0.0.1"},
		)),
	)
}

// TestApply_JSON_Remove_JSONPath_RemovesPrompts verifies targeted field
// removal via the JSON processor path.
func TestApply_JSON_Remove_JSONPath_RemovesPrompts(t *testing.T) {
	def := defFor("internal/processor/json/testdata/mcp_server_card.json", "application/json")
	testutils.AssertDeepEquals(
		t,
		loadExpected("internal/processor/json/testdata/integration/remove_jsonpath_expected.json"),
		applyOne(t, def, testutils.OnePatch(
			"remove",
			model.Selector{JSONPath: "$.prompts"},
			nil,
		)),
	)
}

// TestApply_JSON_MultiPatch_RealisticOverlaySequence verifies that a sequence
// of four patches is applied in order through the full dispatch chain.
func TestApply_JSON_MultiPatch_RealisticOverlaySequence(t *testing.T) {
	def := defFor("internal/processor/json/testdata/mcp_server_card.json", "application/json")
	testutils.AssertDeepEquals(
		t,
		loadExpected("internal/processor/json/testdata/integration/multi_patch_expected.json"),
		applyOne(t, def, model.Overlay{
			Definitions: []model.OverlayDefinition{{Overlay: model.OrdOverlay{Patches: []model.Patch{
				{
					Action:   "merge",
					Selector: &model.Selector{JSONPath: "$"},
					Data: map[string]any{
						"version":      "1.1.0",
						"x-sap-ord-id": "sap.bookshop:mcpServerCard:catalogservice:v1",
					},
				},
				{
					Action:   "update",
					Selector: &model.Selector{JSONPath: "$._meta"},
					Data: map[string]any{
						"sap/category": "AI Tools",
						"sap/owner":    "team-ai-services",
					},
				},
				{
					Action:   "remove",
					Selector: &model.Selector{JSONPath: "$.prompts"},
					Data:     nil,
				},
				{
					Action:   "merge",
					Selector: &model.Selector{Root: utils.Ptr(true)},
					Data:     map[string]any{"x-sap-stateInfo": map[string]any{"state": "Active"}},
				},
			}}}},
		}),
	)
}

// ============================================================================
// Apply — OpenAPI processor path (JSON + YAML)
// ============================================================================

// openAPIDef builds a ResourceDefinition for the Petstore fixture in the given format,
// with DefinitionType set so CreateFor routes to the OpenAPI processor.
func openAPIDef(format string) model.ResourceDefinition {
	return model.ResourceDefinition{
		Content:        testutils.LoadFixture(fmt.Sprintf("internal/processor/openapi/testdata/petstore.%s", format)),
		MediaType:      fmt.Sprintf("application/%s", format),
		DefinitionType: "openapi-v3",
	}
}

// csnDef builds a ResourceDefinition for the CSN flight model fixture,
// with DefinitionType set so CreateFor routes to the CSN processor.
func csnDef() model.ResourceDefinition {
	return model.ResourceDefinition{
		Content:        testutils.LoadFixture("internal/processor/csn/testdata/flight_model.json"),
		MediaType:      "application/json",
		DefinitionType: "sap-csn-interop-effective-v1",
	}
}

// TestApply_OpenAPI_Merge_Root_AddsStateInfo exercises the OpenAPI processor
// path in both JSON and YAML formats with a root merge.
func TestApply_OpenAPI_Merge_Root_AddsStateInfo(t *testing.T) {
	for _, format := range []string{"json", "yaml"} {
		t.Run(format, func(t *testing.T) {
			def := openAPIDef(format)
			testutils.AssertDeepEquals(
				t,
				loadExpected(fmt.Sprintf("internal/processor/openapi/testdata/integration/merge_root_expected.%s", format)),
				applyOne(t, def, testutils.OnePatch(
					"merge",
					model.Selector{Root: utils.Ptr(true)},
					map[string]any{
						"x-sap-stateInfo": map[string]any{
							"state":           "Active",
							"deprecationDate": "2026-12-31",
						},
					},
				)),
			)
		})
	}
}

// TestApply_OpenAPI_Merge_JSONPath_UpdatesInfoVersion bumps the API version
// and adds an x-sap-ord-id via the OpenAPI processor in both formats.
func TestApply_OpenAPI_Merge_JSONPath_UpdatesInfoVersion(t *testing.T) {
	for _, format := range []string{"json", "yaml"} {
		t.Run(format, func(t *testing.T) {
			def := openAPIDef(format)
			testutils.AssertDeepEquals(
				t,
				loadExpected(fmt.Sprintf("internal/processor/openapi/testdata/integration/merge_jsonpath_info_expected.%s", format)),
				applyOne(t, def, testutils.OnePatch(
					"merge",
					model.Selector{JSONPath: "$.info"},
					map[string]any{
						"version":      "2.0.0",
						"x-sap-ord-id": "sap.petstore:apiResource:petstore:v2",
					},
				)),
			)
		})
	}
}

// TestApply_OpenAPI_Merge_Operation_UpdatesListPetsDescription exercises the
// concept-level Operation selector through the OpenAPI processor.
func TestApply_OpenAPI_Merge_Operation_UpdatesListPetsDescription(t *testing.T) {
	for _, format := range []string{"json", "yaml"} {
		t.Run(format, func(t *testing.T) {
			def := openAPIDef(format)
			testutils.AssertDeepEquals(
				t,
				loadExpected(fmt.Sprintf("internal/processor/openapi/testdata/integration/merge_operation_expected.%s", format)),
				applyOne(t, def, testutils.OnePatch(
					"merge",
					model.Selector{Operation: "listPets"},
					map[string]any{
						"description":  "Returns a paginated list of all pets. Deprecated: use /v2/pets instead.",
						"x-deprecated": true,
					},
				)),
			)
		})
	}
}

// TestApply_OpenAPI_Remove_Operation_RemovesCreatePets verifies concept-level
// operation removal through the OpenAPI processor.
func TestApply_OpenAPI_Remove_Operation_RemovesCreatePets(t *testing.T) {
	for _, format := range []string{"json", "yaml"} {
		t.Run(format, func(t *testing.T) {
			def := openAPIDef(format)
			testutils.AssertDeepEquals(
				t,
				loadExpected(fmt.Sprintf("internal/processor/openapi/testdata/integration/remove_operation_expected.%s", format)),
				applyOne(t, def, testutils.OnePatch(
					"remove",
					model.Selector{Operation: "createPets"},
					nil,
				)),
			)
		})
	}
}

// TestApply_OpenAPI_MultiPatch_RealisticOverlaySequence verifies a five-patch
// sequence through the full OpenAPI dispatch chain in both formats.
func TestApply_OpenAPI_MultiPatch_RealisticOverlaySequence(t *testing.T) {
	for _, format := range []string{"json", "yaml"} {
		t.Run(format, func(t *testing.T) {
			def := openAPIDef(format)
			testutils.AssertDeepEquals(
				t,
				loadExpected(fmt.Sprintf("internal/processor/openapi/testdata/integration/multi_patch_expected.%s", format)),
				applyOne(t, def, model.Overlay{
					Definitions: []model.OverlayDefinition{{Overlay: model.OrdOverlay{Patches: []model.Patch{
						{
							Action:   "merge",
							Selector: &model.Selector{JSONPath: "$.info"},
							Data: map[string]any{
								"version":      "1.1.0",
								"x-sap-ord-id": "sap.petstore:apiResource:petstore:v1",
							},
						},
						{
							Action:   "update",
							Selector: &model.Selector{JSONPath: "$.servers"},
							Data: []any{
								map[string]any{
									"url":         "https://api.petstore.example/v1",
									"description": "Production",
								},
							},
						},
						{
							Action:   "remove",
							Selector: &model.Selector{JSONPath: "$.externalDocs"},
							Data:     nil,
						},
						{
							Action:   "merge",
							Selector: &model.Selector{Operation: "listPets"},
							Data: map[string]any{
								"description":  "Returns a paginated list of all pets. Deprecated: use /v2/pets instead.",
								"x-deprecated": true,
							},
						},
						{
							Action:   "merge",
							Selector: &model.Selector{Operation: "showPetById", Parameter: "petId"},
							Data: map[string]any{
								"description": "The unique identifier of the pet. Must be a non-empty string.",
								"example":     "pet-42",
							},
						},
					}}}},
				}),
			)
		})
	}
}

// ============================================================================
// Apply — CSN processor path
// ============================================================================

// TestApply_CSN_Merge_EntityType_AddsRepresentativeKey exercises the concept-
// level EntityType selector through the CSN processor dispatch path.
func TestApply_CSN_Merge_EntityType_AddsRepresentativeKey(t *testing.T) {
	def := csnDef()
	testutils.AssertDeepEquals(
		t,
		loadExpected("internal/processor/csn/testdata/integration/merge_entitytype_expected.json"),
		applyOne(t, def, testutils.OnePatch(
			"merge",
			model.Selector{EntityType: "Airline"},
			map[string]any{"@ObjectModel.representativeKey": map[string]any{"=": "AirlineID"}},
		)),
	)
}

// TestApply_CSN_Merge_EntityTypeWithProperty_RenamesElementLabel exercises the
// EntityType + PropertyType selector through the CSN processor dispatch path.
func TestApply_CSN_Merge_EntityTypeWithProperty_RenamesElementLabel(t *testing.T) {
	def := csnDef()
	testutils.AssertDeepEquals(
		t,
		loadExpected("internal/processor/csn/testdata/integration/merge_entitytype_property_expected.json"),
		applyOne(t, def, testutils.OnePatch(
			"merge",
			model.Selector{EntityType: "Airline", PropertyType: "AirlineID"},
			map[string]any{"@EndUserText.label": "Airline Code"},
		)),
	)
}

// TestApply_CSN_Remove_EntityType_RemovesCountriesTexts verifies entity removal
// through the CSN processor dispatch path.
func TestApply_CSN_Remove_EntityType_RemovesCountriesTexts(t *testing.T) {
	def := csnDef()
	testutils.AssertDeepEquals(
		t,
		loadExpected("internal/processor/csn/testdata/integration/remove_entitytype_expected.json"),
		applyOne(t, def, testutils.OnePatch(
			"remove",
			model.Selector{EntityType: "Countries_texts"},
			nil,
		)),
	)
}

// TestApply_CSN_MultiPatch_RealisticOverlaySequence verifies a four-patch
// sequence through the full CSN dispatch chain.
func TestApply_CSN_MultiPatch_RealisticOverlaySequence(t *testing.T) {
	def := csnDef()
	testutils.AssertDeepEquals(
		t,
		loadExpected("internal/processor/csn/testdata/integration/multi_patch_expected.json"),
		applyOne(t, def, model.Overlay{
			Definitions: []model.OverlayDefinition{{Overlay: model.OrdOverlay{Patches: []model.Patch{
				{
					Action:   "merge",
					Selector: &model.Selector{EntityType: "FlightConnection"},
					Data:     map[string]any{"@EndUserText.label": "Route"},
				},
				{
					Action:   "merge",
					Selector: &model.Selector{EntityType: "Flight"},
					Data:     map[string]any{"@Core.Description": "A scheduled flight instance on a given date."},
				},
				{
					Action:   "remove",
					Selector: &model.Selector{EntityType: "Countries_texts"},
					Data:     nil,
				},
				{
					Action:   "update",
					Selector: &model.Selector{EntityType: "Airport", PropertyType: "City"},
					Data: map[string]any{
						"@EndUserText.label":  "City",
						"@Semantics.cityName": true,
						"type":                "cds.String",
						"length":              int64(40),
					},
				},
			}}}},
		}),
	)
}
