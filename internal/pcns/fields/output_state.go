package fields

import (
	"fmt"
	"strconv"
)

const (
	outputStateRuntimeCalibration = "runtime_calibration"
	outputStateSmartTrim          = "smart_trim"
	outputStateSmartBoost         = "smart_boost"
	outputStateOnline             = "online"
	outputStateOnBattery          = "on_battery"
	outputStateOverload           = "overload"
	outputStateLowBattery         = "low_battery"
	outputStateReplaceBattery     = "replace_battery"
)

var outputStateBits = []struct {
	name string
	bit  uint
}{
	{name: outputStateRuntimeCalibration, bit: 0},
	{name: outputStateSmartTrim, bit: 1},
	{name: outputStateSmartBoost, bit: 2},
	{name: outputStateOnline, bit: 3},
	{name: outputStateOnBattery, bit: 4},
	{name: outputStateOverload, bit: 5},
	{name: outputStateLowBattery, bit: 6},
	{name: outputStateReplaceBattery, bit: 7},
}

func (f *OutputStateField) outputStateObservations(values RawValues) ([]ValueObservation, error) {
	raw, ok := latestValue(values[f.Code()])
	if !ok {
		return nil, nil
	}

	bits, err := strconv.ParseUint(raw, 16, 64)
	if err != nil {
		return nil, fmt.Errorf("field %s: parse hex bitfield: %w", f.Code(), err)
	}

	observations := make([]ValueObservation, 0, len(outputStateBits))
	for _, stateBit := range outputStateBits {
		value := 0.0
		if bitSet(bits, stateBit.bit) {
			value = 1
		}
		observations = append(observations, ValueObservation{
			Value:       value,
			LabelValues: []string{stateBit.name},
		})
	}
	return observations, nil
}

func bitSet(value uint64, bit uint) bool {
	return value&(1<<bit) != 0
}
