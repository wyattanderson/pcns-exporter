package fields

import "strings"

var transferCauseLabels = map[string]string{
	"O": "no_transfer",
	"R": "rate_of_line_voltage_change",
	"H": "high_line_voltage",
	"L": "low_line_voltage",
	"T": "spike",
	"S": "self_test",
	"K": "graceful_shutdown",
	"B": "breaker_trip",
}

var transferCauses = []string{
	"no_transfer",
	"rate_of_line_voltage_change",
	"high_line_voltage",
	"low_line_voltage",
	"spike",
	"self_test",
	"graceful_shutdown",
	"breaker_trip",
}

func (f *TransferCauseField) transferCauseObservations(values RawValues) ([]ValueObservation, error) {
	raw, ok := latestValue(values[f.Code()])
	if !ok {
		return nil, nil
	}

	code := strings.ToUpper(raw)
	cause, ok := transferCauseLabels[code]
	if !ok {
		cause = "unknown_" + strings.ToLower(raw)
	}

	observations := make([]ValueObservation, 0, len(transferCauses)+1)
	for _, knownCause := range transferCauses {
		value := 0.0
		if knownCause == cause {
			value = 1
		}
		observations = append(observations, ValueObservation{
			Value:       value,
			LabelValues: []string{knownCause},
		})
	}

	if !ok {
		observations = append(observations, ValueObservation{
			Value:       1,
			LabelValues: []string{cause},
		})
	}
	return observations, nil
}
