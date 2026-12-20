// Package settlementsamples prints the sample settlements that the E2E seed
// inserts (e2e/utils/settlements/settlement-samples.ts):
//
//	bin/e2etool settlement-samples 2025
//
// prints one JSON line {"utility": {header, summaries, lines, readings},
// "annual": {header, items}} with the values the seed passes to its SQL.
package settlementsamples

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements/settlementtest"
)

// Samples are the sample settlements of one year.
type Samples struct {
	Utility settlements.UtilityData `json:"utility"`
	Annual  settlements.AnnualData  `json:"annual"`
}

var errUsage = errors.New("usage: settlement-samples <year>")

// Run prints the samples of the year named by args[0].
func Run(args []string, stdout io.Writer) error {
	if len(args) != 1 {
		return errUsage
	}
	year, err := strconv.Atoi(args[0])
	if err != nil {
		return errUsage
	}
	samples, err := Build(year)
	if err != nil {
		return fmt.Errorf("settlement-samples: %w", err)
	}
	enc := json.NewEncoder(stdout)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(samples); err != nil {
		return fmt.Errorf("settlement-samples: %w", err)
	}
	return nil
}

// Build returns the samples of a year.
func Build(year int) (Samples, error) {
	utility, err := settlementtest.UtilitySample(year)
	if err != nil {
		return Samples{}, err
	}
	annual, err := settlementtest.AnnualSample(year)
	if err != nil {
		return Samples{}, err
	}
	return Samples{Utility: utility, Annual: annual}, nil
}
