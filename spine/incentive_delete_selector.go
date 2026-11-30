package spine

import (
	"bytes"
	"encoding/json"
	"errors"
	"slices"

	"github.com/Project-Helianthus/helianthus-spine-go/model"
)

func validateIncentiveTableDeleteSelectors(message []byte, datagram model.DatagramType) error {
	if datagram.Header.CmdClassifier == nil || *datagram.Header.CmdClassifier != model.CmdClassifierTypeWrite || len(datagram.Payload.Cmd) == 0 {
		return nil
	}

	// ProcessCmd dispatches the first command in the payload.
	command := datagram.Payload.Cmd[0]
	if command.IncentiveTableData == nil || !slices.ContainsFunc(command.Filter, isDeleteFilter) {
		return nil
	}

	// Keep the normal model decode permissive and inspect only selector values
	// in the original message. The field and slice layout matches the model.
	var original struct {
		Datagram struct {
			Payload struct {
				Cmd []struct {
					Filter []struct {
						Selector incentiveDeleteSelector `json:"incentiveTableDataSelectors"`
					} `json:"filter"`
				} `json:"cmd"`
			} `json:"payload"`
		} `json:"datagram"`
	}
	if err := json.Unmarshal(message, &original); err != nil {
		return err
	}
	for i, filter := range command.Filter {
		if isDeleteFilter(filter) && original.Datagram.Payload.Cmd[0].Filter[i].Selector.unsupported {
			return errors.New("unsupported incentive table delete selector")
		}
	}
	return nil
}

func isDeleteFilter(filter model.FilterType) bool {
	control := filter.CmdControl
	return control != nil && control.Partial == nil && control.Delete != nil
}

type incentiveDeleteSelector struct {
	unsupported bool
}

func (s *incentiveDeleteSelector) UnmarshalJSON(value []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(value))
	decoder.DisallowUnknownFields()
	var selector model.IncentiveTableDataSelectorsType
	if err := decoder.Decode(&selector); err != nil {
		// Retain the failure across repeated occurrences of the selector member.
		s.unsupported = true
	}
	return nil
}
