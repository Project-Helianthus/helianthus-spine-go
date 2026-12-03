package spine

import "github.com/Project-Helianthus/helianthus-spine-go/model"

func receivePartialDiagnosis[T any](field *FunctionData[T], data any, partial *model.FilterType) (any, *model.ErrorType) {
	incoming, ok := data.(*T)
	if !ok || incoming == nil || partial.CmdControl == nil || partial.CmdControl.Partial == nil {
		return nil, model.NewErrorTypeFromString("invalid diagnosis partial update")
	}
	if filter, err := partial.Data(); err == nil &&
		(filter.Function == nil || *filter.Function != field.FunctionType() || filter.Selector != nil) {
		return nil, model.NewErrorTypeFromString("invalid diagnosis partial selector")
	}
	current := field.DataCopy()
	if current == nil {
		current = new(T)
	}
	model.CopyNonNilDataFromItemToItem(incoming, current)
	return field.UpdateData(false, true, current, nil, nil)
}
