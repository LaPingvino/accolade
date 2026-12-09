// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"errors"
	"io/fs"

	"github.com/LaPingvino/lexington/production"
	"github.com/LaPingvino/lexington/versions"
)

// The shooting schedule (docs/PRODUCTION.md §14, step 8): the shoot days
// in order, each with its date, call time and location notes and its
// scenes in shooting order; the scenes on no day are the unscheduled
// pool. Its model, its file (assets/production/schedule.json) and how a
// strip finds its scene again are Lexington's (production.Schedule), so
// its command line makes the one-liner, the Day Out of Days and the
// calendar of a bundle; Accolade keeps the file in the script's extras
// as the breakdown is (the bundle's, else the kept copy, else
// Name.production/ beside the script), never in the text.

const scheduleName = production.ScheduleName

// readSchedule reads the extras' schedule (an empty one if none).
func readSchedule(r versions.Reader) (production.Schedule, error) {
	data, err := r.ReadExtra(scheduleName)
	if errors.Is(err, fs.ErrNotExist) {
		return production.Schedule{Version: 1}, nil
	}
	if err != nil {
		return production.Schedule{Version: 1}, err
	}
	return production.ParseSchedule(data)
}
