package spine

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/Project-Helianthus/helianthus-spine-go/model"
	"github.com/stretchr/testify/require"
)

func incentiveTableDeleteMessage(classifier, control, command, selectors string) []byte {
	filter := fmt.Sprintf(`{"cmdControl":{%q:{}},%s}`, control, selectors)
	return incentiveTableMessage(classifier, command, filter)
}

func incentiveTableMessage(classifier, command, filters string) []byte {
	return []byte(fmt.Sprintf(`{"datagram":{"header":{"cmdClassifier":%q,"msgCounter":1},
		"payload":{"cmd":[{%q:{},"filter":[%s]}]}}}`, classifier, command, filters))
}

func TestDecodeIncentiveTableDeleteWithPartialFilter(t *testing.T) {
	const narrower = `"incentiveTableDataSelectors":{"tariff":{"tariffId":17,"tierId":5}}`
	partial := `{"cmdControl":{"partial":{}},` + narrower + `}`
	wholeTariff := `{"cmdControl":{"delete":{}},` + tariffSelector(17) + `}`
	var decoded model.Datagram
	message := incentiveTableMessage("write", "incentiveTableData", partial+","+wholeTariff)
	require.NoError(t, decodeIncomingSpineDatagram(message, &decoded))

	narrowerDelete := `{"cmdControl":{"delete":{}},` + narrower + `}`
	message = incentiveTableMessage("write", "incentiveTableData", partial+","+narrowerDelete)
	decoded = model.Datagram{}
	require.ErrorContains(t, decodeIncomingSpineDatagram(message, &decoded), "incentive table delete selector")
}

func tariffSelector(id model.TariffIdType) string {
	return fmt.Sprintf(`"incentiveTableDataSelectors":{"tariff":{"tariffId":%d}}`, id)
}

func TestDecodeIncentiveTableDeleteSelector(t *testing.T) {
	const unsupported = `"incentiveTableDataSelectors":{"tariff":{"tariffId":17,"tierId":5}}`
	tests := []struct {
		name       string
		classifier string
		control    string
		command    string
		selectors  string
		wantError  bool
	}{
		{"unknown selector member", "write", "delete", "incentiveTableData",
			`"incentiveTableDataSelectors":{"tariff":{"tariffId":17},"incentiveSlot":{}}`, true},
		{"unknown tariff member", "write", "delete", "incentiveTableData", unsupported, true},
		{"unknown null member", "write", "delete", "incentiveTableData",
			`"incentiveTableDataSelectors":{"tariff":{"tariffId":17,"tierId":null}}`, true},
		{"later selector cannot hide unknown member", "write", "delete", "incentiveTableData",
			unsupported + "," + tariffSelector(17), true},
		{"model selector members", "write", "delete", "incentiveTableData",
			`"incentiveTableDataSelectors":{"tariff":{"tariffId":17,"activeTierId":5}}`, false},
		{"read reply", "reply", "delete", "incentiveTableData", unsupported, false},
		{"ordinary partial write", "write", "partial", "incentiveTableData", unsupported, false},
		{"unrelated command", "write", "delete", "measurementListData",
			`"measurementListDataSelectors":{"measurementId":5,"futureSelector":1}`, false},
		{"unrelated filter member", "write", "delete", "incentiveTableData",
			tariffSelector(17) + `,"futureFilterMember":{}`, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			message := incentiveTableDeleteMessage(tt.classifier, tt.control, tt.command, tt.selectors)
			var decoded model.Datagram
			err := decodeIncomingSpineDatagram(message, &decoded)
			if tt.wantError {
				require.ErrorContains(t, err, "incentive table delete selector")
				return
			}
			require.NoError(t, err)
			var baseline model.Datagram
			require.NoError(t, json.Unmarshal(message, &baseline))
			require.Equal(t, baseline, decoded)
		})
	}
}
