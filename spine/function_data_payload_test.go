package spine

import (
	"testing"

	"github.com/Project-Helianthus/helianthus-spine-go/model"
)

func TestFilteredUpdatesPreserveAddressedPayloadAndPreviousSnapshot(t *testing.T) {
	key := model.DeviceConfigurationKeyIdType(3)
	selector := &model.DeviceConfigurationKeyValueListDataSelectorsType{KeyId: &key}
	makeList := func(number model.NumberType) *model.DeviceConfigurationKeyValueListDataType {
		return &model.DeviceConfigurationKeyValueListDataType{
			DeviceConfigurationKeyValueData: []model.DeviceConfigurationKeyValueDataType{
				{KeyId: &key, Value: &model.DeviceConfigurationKeyValueValueType{
					ScaledNumber: &model.ScaledNumberType{Number: &number},
				}},
			},
		}
	}
	store := NewFunctionData[model.DeviceConfigurationKeyValueListDataType](model.FunctionTypeDeviceConfigurationKeyValueListData)
	earlier := makeList(61)
	if _, err := store.UpdateData(false, true, earlier, nil, nil); err != nil {
		t.Fatalf("full update: %v", err)
	}
	snapshot := store.DataCopy()
	partial := &model.FilterType{
		CmdControl: &model.CmdControlType{Partial: &model.ElementTagType{}},
		DeviceConfigurationKeyValueListDataSelectors: selector,
	}
	if _, err := store.UpdateData(false, true, makeList(62), partial, nil); err != nil {
		t.Fatalf("filtered update: %v", err)
	}
	updated := store.DataCopy()
	if got := *updated.DeviceConfigurationKeyValueData[0].Value.ScaledNumber.Number; got != 62 {
		t.Fatalf("stored value = %d, want 62", got)
	}
	deletion := &model.FilterType{
		CmdControl: &model.CmdControlType{Delete: &model.ElementTagType{}},
		DeviceConfigurationKeyValueListDataSelectors: selector,
	}
	if _, err := store.UpdateData(false, true, new(model.DeviceConfigurationKeyValueListDataType), nil, deletion); err != nil {
		t.Fatalf("filtered delete: %v", err)
	}
	if got := len(store.DataCopy().DeviceConfigurationKeyValueData); got != 0 {
		t.Fatalf("stored rows after deletion = %d, want 0", got)
	}
	for name, payload := range map[string]*model.DeviceConfigurationKeyValueListDataType{"original command": earlier, "prior data copy": snapshot} {
		rows := payload.DeviceConfigurationKeyValueData
		if len(rows) != 1 || *rows[0].Value.ScaledNumber.Number != 61 {
			t.Errorf("%s changed following later filtered traffic: %+v", name, rows)
		}
	}
}
