package overlays

import (
	"github.com/open-resource-discovery/overlay-golang/errors"
	"github.com/open-resource-discovery/overlay-golang/internal/common/utils"
	"github.com/open-resource-discovery/overlay-golang/internal/processor"
	"github.com/open-resource-discovery/overlay-golang/model"
)

func IsApplicable(overlay model.Overlay, definition model.ResourceDefinition) bool {
	return 0 < len(
		utils.Filter(overlay.Targets, func(target model.OverlayResourceTarget) bool {
			return target.OrdID == definition.OrdID &&
				target.ResourceDefinition.Purpose == definition.Purpose &&
				target.ResourceDefinition.MediaType == definition.MediaType &&
				target.ResourceDefinition.Type == definition.DefinitionType &&
				target.ResourceDefinition.Visibility == definition.Visibility
		}),
	)
}

func Apply(overlay model.Overlay, definition model.ResourceDefinition) (result model.ResourceDefinition, err *errors.OverlayError) {
	defer func() {
		if r := recover(); r != nil {
			err = errors.Wrap(errors.WrapPrefix(r, "unexpected error occurred"), errors.Severity_Fatal)
		}
	}()

	return processor.MustCreateFor(definition).Apply(overlay)
}
