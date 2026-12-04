package model

import (
	"testing"

	"github.com/Project-Helianthus/helianthus-spine-go/util"
	"github.com/stretchr/testify/assert"
)

type TestUpdateData struct {
	Id           *uint `eebus:"key"`
	IsChangeable *bool `eebus:"writecheck"`
	DataItem     *int
}

type TestUpdater struct {
	// updateSelectorHashKey *string
	// deleteSelectorHashKey *string
}

func TestUpdateList_NewItem(t *testing.T) {
	existingData := []TestUpdateData{{Id: util.Ptr(uint(1)), DataItem: util.Ptr(int(1))}}
	newData := []TestUpdateData{{Id: util.Ptr(uint(2)), DataItem: util.Ptr(int(2))}}

	expectedResult := []TestUpdateData{{Id: util.Ptr(uint(1)), DataItem: util.Ptr(int(1))}, {Id: util.Ptr(uint(2)), DataItem: util.Ptr(int(2))}}

	// Act
	result, boolV := UpdateList(false, existingData, newData, nil, nil)

	assert.True(t, boolV)
	assert.Equal(t, expectedResult, result)

	expectedResult = []TestUpdateData{{Id: util.Ptr(uint(1)), DataItem: util.Ptr(int(1))}}

	// Act
	result, boolV = UpdateList(true, existingData, newData, nil, nil)

	assert.False(t, boolV)
	assert.Equal(t, expectedResult, result)
}

func TestUpdateList_ChangedItem(t *testing.T) {
	existingData := []TestUpdateData{{Id: util.Ptr(uint(1)), IsChangeable: util.Ptr(false), DataItem: util.Ptr(int(1))}}
	newData := []TestUpdateData{{Id: util.Ptr(uint(1)), DataItem: util.Ptr(int(2))}}

	expectedResult := []TestUpdateData{{Id: util.Ptr(uint(1)), IsChangeable: util.Ptr(false), DataItem: util.Ptr(int(2))}}

	// Act
	result, boolV := UpdateList(false, existingData, newData, nil, nil)

	assert.True(t, boolV)
	assert.Equal(t, expectedResult, result)

	expectedResult = []TestUpdateData{{Id: util.Ptr(uint(1)), IsChangeable: util.Ptr(false), DataItem: util.Ptr(int(1))}}

	// Act
	result, boolV = UpdateList(true, existingData, newData, nil, nil)

	assert.False(t, boolV)
	assert.Equal(t, expectedResult, result)
}

func TestUpdateList_NewAndChangedItem(t *testing.T) {
	existingData := []TestUpdateData{{Id: util.Ptr(uint(1)), DataItem: util.Ptr(int(1))}}
	newData := []TestUpdateData{{Id: util.Ptr(uint(1)), DataItem: util.Ptr(int(2))}, {Id: util.Ptr(uint(3)), DataItem: util.Ptr(int(3))}}

	expectedResult := []TestUpdateData{{Id: util.Ptr(uint(1)), DataItem: util.Ptr(int(2))}, {Id: util.Ptr(uint(3)), DataItem: util.Ptr(int(3))}}

	// Act
	result, boolV := UpdateList(false, existingData, newData, nil, nil)

	assert.True(t, boolV)
	assert.Equal(t, expectedResult, result)

	expectedResult = []TestUpdateData{{Id: util.Ptr(uint(1)), DataItem: util.Ptr(int(1))}}

	// Act
	result, boolV = UpdateList(true, existingData, newData, nil, nil)

	assert.False(t, boolV)
	assert.Equal(t, expectedResult, result)
}

func TestUpdateList_ItemWithNoIdentifier(t *testing.T) {
	existingData := []TestUpdateData{{Id: util.Ptr(uint(1)), DataItem: util.Ptr(int(1))}, {Id: util.Ptr(uint(2)), DataItem: util.Ptr(int(2))}}
	newData := []TestUpdateData{{DataItem: util.Ptr(int(3))}}

	expectedResult := []TestUpdateData{{Id: util.Ptr(uint(1)), DataItem: util.Ptr(int(3))}, {Id: util.Ptr(uint(2)), DataItem: util.Ptr(int(3))}}

	// Act
	result, boolV := UpdateList(false, existingData, newData, nil, nil)

	assert.True(t, boolV)
	assert.Equal(t, expectedResult, result)

	expectedResult = []TestUpdateData{{Id: util.Ptr(uint(1)), DataItem: util.Ptr(int(3))}, {Id: util.Ptr(uint(2)), DataItem: util.Ptr(int(3))}}

	// Act
	result, boolV = UpdateList(true, existingData, newData, nil, nil)

	assert.False(t, boolV)
	assert.Equal(t, expectedResult, result)
}

func TestUpdateList_FilterDelete(t *testing.T) {
	existingData := []LoadControlLimitDataType{
		{
			LimitId: util.Ptr(LoadControlLimitIdType(0)),
			Value:   NewScaledNumberType(0),
		},
		{
			LimitId: util.Ptr(LoadControlLimitIdType(1)),
			Value:   NewScaledNumberType(0),
		},
	}
	newData := []LoadControlLimitDataType{
		{
			LimitId: util.Ptr(LoadControlLimitIdType(1)),
			Value:   NewScaledNumberType(10),
		},
	}

	expectedResult := []LoadControlLimitDataType{
		{
			LimitId: util.Ptr(LoadControlLimitIdType(1)),
			Value:   NewScaledNumberType(10),
		},
	}

	filterDelete := &FilterType{CmdControl: &CmdControlType{Delete: &ElementTagType{}}}
	filterDelete.CmdControl.Delete = new(ElementTagType)
	filterDelete.LoadControlLimitListDataSelectors = &LoadControlLimitListDataSelectorsType{
		LimitId: util.Ptr(LoadControlLimitIdType(0)),
	}

	filterPartial := NewFilterTypePartial()
	filterPartial.LoadControlLimitListDataSelectors = &LoadControlLimitListDataSelectorsType{
		LimitId: util.Ptr(LoadControlLimitIdType(1)),
	}

	// Act
	result, boolV := UpdateList(false, existingData, newData, filterPartial, filterDelete)

	assert.True(t, boolV)
	assert.Equal(t, expectedResult, result)

	newData = []LoadControlLimitDataType{
		{
			Value: NewScaledNumberType(10),
		},
	}

	expectedResult = []LoadControlLimitDataType{
		{
			LimitId: util.Ptr(LoadControlLimitIdType(0)),
			Value:   NewScaledNumberType(0),
		},
		{
			LimitId: util.Ptr(LoadControlLimitIdType(1)),
			Value:   NewScaledNumberType(0),
		},
	}

	// Act
	result, boolV = UpdateList(true, existingData, newData, filterPartial, filterDelete)

	assert.False(t, boolV)
	assert.Equal(t, expectedResult, result)
}

func TestRemoveFieldFromType(t *testing.T) {
	items := &LoadControlLimitListDataType{
		LoadControlLimitData: []LoadControlLimitDataType{
			{
				LimitId: util.Ptr(LoadControlLimitIdType(1)),
				Value:   NewScaledNumberType(16.0),
			},
		},
	}

	elements := &LoadControlLimitDataElementsType{
		Value: &ScaledNumberElementsType{},
	}

	RemoveElementFromItem(&items.LoadControlLimitData[0], elements)

	var nilValue *ScaledNumberType

	assert.Equal(t, nilValue, items.LoadControlLimitData[0].Value)
}

// TODO: Fix, as these tests won't work right now as TestUpdater doesn't use FilterProvider and its data structure
/*
func TestUpdateList_UpdateSelector(t *testing.T) {
	existingData := []TestUpdateData{{Id: util.Ptr(1), DataItem: 1}, {Id: util.Ptr(2), DataItem: 2}}
	newData := []TestUpdateData{{DataItem: 3}}

	dataProvider := &TestUpdater{
		updateSelectorHashKey: util.Ptr("1"),
	}
	expectedResult := []TestUpdateData{{Id: util.Ptr(1), DataItem: 3}, {Id: util.Ptr(2), DataItem: 2}}

	// Act
	result := UpdateList[TestUpdateData](existingData, newData, dataProvider)

	assert.Equal(t, expectedResult, result)
}

func TestUpdateList_DeleteSelector(t *testing.T) {
	existingData := []TestUpdateData{{Id: util.Ptr(1), DataItem: 1}, {Id: util.Ptr(2), DataItem: 2}}
	newData := []TestUpdateData{{Id: util.Ptr(0), DataItem: 0}}

	dataProvider := &TestUpdater{
		deleteSelectorHashKey: util.Ptr("1"),
	}
	expectedResult := []TestUpdateData{{Id: util.Ptr(2), DataItem: 2}}

	// Act
	result := UpdateList[TestUpdateData](existingData, newData, dataProvider)

	assert.Equal(t, expectedResult, result)
}
*/

func TestTimeSeriesSelectedSlotDelete(t *testing.T) {
	seriesID, otherID := util.Ptr(TimeSeriesIdType(0)), util.Ptr(TimeSeriesIdType(2))
	slotID, siblingID := util.Ptr(TimeSeriesSlotIdType(0)), util.Ptr(TimeSeriesSlotIdType(3))
	period := &TimePeriodType{StartTime: util.Ptr(AbsoluteOrRelativeTimeType("PT0S"))}
	first := TimeSeriesSlotType{TimeSeriesSlotId: slotID, MaxValue: NewScaledNumberType(10)}
	sibling := TimeSeriesSlotType{TimeSeriesSlotId: siblingID, MaxValue: NewScaledNumberType(20)}
	selected := TimeSeriesDataType{TimeSeriesId: seriesID, TimePeriod: period, TimeSeriesSlot: []TimeSeriesSlotType{first, sibling}}
	other := TimeSeriesDataType{TimeSeriesId: otherID, TimeSeriesSlot: []TimeSeriesSlotType{first}}
	data := TimeSeriesListDataType{TimeSeriesData: []TimeSeriesDataType{selected, other}}

	remove := func(series *TimeSeriesIdType, slot *TimeSeriesSlotIdType, elements *TimeSeriesDataElementsType) bool {
		cmd := CmdType{TimeSeriesListData: &TimeSeriesListDataType{}, Filter: []FilterType{{
			CmdControl:                  &CmdControlType{Delete: &ElementTagType{}},
			TimeSeriesListDataSelectors: &TimeSeriesListDataSelectorsType{TimeSeriesId: series, TimeSeriesSlotId: slot},
			TimeSeriesDataElements:      elements,
		}}}
		partial, deletion := cmd.ExtractFilter()
		_, success := data.UpdateList(true, true, cmd.TimeSeriesListData, partial, deletion)
		return success
	}

	assert.True(t, remove(util.Ptr(TimeSeriesIdType(9)), slotID, nil))
	assert.True(t, remove(seriesID, util.Ptr(TimeSeriesSlotIdType(9)), nil))
	assert.False(t, remove(nil, slotID, nil))
	assert.False(t, remove(nil, nil, nil))
	assert.False(t, remove(seriesID, slotID, &TimeSeriesDataElementsType{TimePeriod: &TimePeriodElementsType{}}))
	assert.Equal(t, []TimeSeriesDataType{selected, other}, data.TimeSeriesData)

	assert.True(t, remove(seriesID, slotID, &TimeSeriesDataElementsType{TimeSeriesSlot: &TimeSeriesSlotElementsType{}}))
	remaining := selected
	remaining.TimeSeriesSlot = []TimeSeriesSlotType{sibling}
	assert.Equal(t, []TimeSeriesDataType{remaining, other}, data.TimeSeriesData)
	assert.Equal(t, []TimeSeriesSlotType{first, sibling}, selected.TimeSeriesSlot)

	assert.True(t, remove(seriesID, siblingID, nil))
	remaining.TimeSeriesSlot = []TimeSeriesSlotType{}
	assert.Equal(t, []TimeSeriesDataType{remaining, other}, data.TimeSeriesData)
}

func TestIncentiveTableSelectedTariffDelete(t *testing.T) {
	id, otherID := util.Ptr(TariffIdType(0)), util.Ptr(TariffIdType(2))
	selected := IncentiveTableType{Tariff: &TariffDataType{TariffId: id}, IncentiveSlot: []IncentiveTableIncentiveSlotType{{}}}
	other := IncentiveTableType{Tariff: &TariffDataType{TariffId: otherID}, IncentiveSlot: []IncentiveTableIncentiveSlotType{{}, {}}}
	unkeyed := IncentiveTableType{Tariff: &TariffDataType{}}
	initial := []IncentiveTableType{selected, other, unkeyed}
	data := IncentiveTableDataType{IncentiveTable: initial}

	remove := func(selector *IncentiveTableDataSelectorsType, persist bool) (any, bool) {
		cmd := CmdType{IncentiveTableData: &IncentiveTableDataType{}, Filter: []FilterType{{
			CmdControl:                  &CmdControlType{Delete: &ElementTagType{}},
			IncentiveTableDataSelectors: selector,
		}}}
		partial, deletion := cmd.ExtractFilter()
		updater, supported := any(&data).(Updater)
		if !assert.True(t, supported, "incentive table values must support a selected delete") {
			return nil, false
		}
		return updater.UpdateList(true, persist, cmd.IncentiveTableData, partial, deletion)
	}

	for _, selector := range []*IncentiveTableDataSelectorsType{
		nil,
		{},
		{Tariff: &TariffListDataSelectorsType{}},
		{Tariff: &TariffListDataSelectorsType{TariffId: id, ActiveTierId: util.Ptr(TierIdType(1))}},
	} {
		_, success := remove(selector, true)
		assert.False(t, success)
		assert.Equal(t, initial, data.IncentiveTable)
	}

	_, success := remove(&IncentiveTableDataSelectorsType{Tariff: &TariffListDataSelectorsType{TariffId: util.Ptr(TariffIdType(9))}}, true)
	assert.True(t, success)
	assert.Equal(t, initial, data.IncentiveTable)
	selector := &IncentiveTableDataSelectorsType{Tariff: &TariffListDataSelectorsType{TariffId: id}}
	preview, success := remove(selector, false)
	assert.True(t, success)
	assert.Equal(t, []IncentiveTableType{other, unkeyed}, preview)
	assert.Equal(t, initial, data.IncentiveTable)
	_, success = remove(selector, true)
	assert.True(t, success)
	assert.Equal(t, []IncentiveTableType{other, unkeyed}, data.IncentiveTable)
	assert.Equal(t, []IncentiveTableType{selected, other, unkeyed}, initial)
}
