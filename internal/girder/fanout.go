package girder

import "fmt"

func FanoutMark(targets []string, fn func(string) error) (done bool, err error) {
	if len(targets) == 0 {
		return true, nil
	}
	var first error
	for _, t := range targets {
		if e := fn(t); e != nil && first == nil {
			first = e
		}
	}
	// done is true only when every target succeeded (err == nil). Any
	// failure makes the batch incomplete, so done must stay false and
	// err carries the first failure for diagnostics.
	if first != nil {
		return false, fmt.Errorf("%s fanout incomplete: %w", "beamcast", first)
	}
	return true, nil
}
