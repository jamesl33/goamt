// Copyright 2020 James Lee <jamesl33info@gmail.com>
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//    http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package subtitles

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/apex/log"
	"github.com/asticode/go-astisub"
)

// filterBatch is the number of cues sent to the judge at once; large enough that a whole file is one request, giving
// the judge full context (a feature film is ~2000 cues).
const filterBatch = 10000

// Judge decides which cues don't belong to the media (adverts, rip/sync credits and so on).
type Judge interface {
	// Junk returns the indexes (into cues) of the cues which don't belong to the media.
	Junk(ctx context.Context, cues []string) ([]int, error)
}

// Confirmer double checks a single cue a judge flagged, using the cues around it.
type Confirmer interface {
	// Junk returns whether the cue at the index of cues doesn't belong to the media.
	Junk(ctx context.Context, cues []string, index int) (bool, error)
}

// Confirmed is a Judge whose flags must also be confirmed, catching the judge's false positives.
type Confirmed struct {
	Judge     Judge
	Confirmer Confirmer
}

var _ Judge = Confirmed{}

// Junk returns the indexes the judge flagged which the confirmer agrees are junk.
func (c Confirmed) Junk(ctx context.Context, cues []string) ([]int, error) {
	flagged, err := c.Judge.Junk(ctx, cues)
	if err != nil {
		return nil, err
	}

	var junk []int

	seen := make(map[int]bool, len(flagged))

	for _, index := range flagged {
		if index < 0 || index >= len(cues) || seen[index] {
			continue
		}

		seen[index] = true

		confirmed, err := c.Confirmer.Junk(ctx, cues, index)
		if err != nil {
			return nil, err
		}

		if !confirmed {
			log.WithFields(log.Fields{"cue": cues[index]}).Debug("Ignoring flag, not confirmed")
			continue
		}

		junk = append(junk, index)
	}

	return junk, nil
}

// dropJunk removes the cues the judge flags, modifying the subtitles in place; out of range indexes are ignored.
func dropJunk(ctx context.Context, judge Judge, subtitles *astisub.Subtitles) error {
	kept := make([]*astisub.Item, 0, len(subtitles.Items))

	for start := 0; start < len(subtitles.Items); start += filterBatch {
		end := start + filterBatch
		if end > len(subtitles.Items) {
			end = len(subtitles.Items)
		}

		batch := subtitles.Items[start:end]

		cues := make([]string, len(batch))
		for i, item := range batch {
			duration := (item.EndAt - item.StartAt).Seconds()
			cues[i] = fmt.Sprintf("[%s +%.3fs] %s", timestamp(item.StartAt), duration,
				strings.Join(strings.Fields(item.String()), " "))
		}

		started := time.Now()

		flagged, err := judge.Junk(ctx, cues)
		if err != nil {
			return err
		}

		fields := log.Fields{"first": start + 1, "cues": len(batch), "flagged": len(flagged), "took": time.Since(started)}
		log.WithFields(fields).Info("Filtered cue batch")

		junk := make(map[int]bool, len(flagged))
		for _, index := range flagged {
			junk[index] = true
		}

		for i, item := range batch {
			if !junk[i] {
				kept = append(kept, item)
				continue
			}

			log.WithFields(log.Fields{"start": item.StartAt, "text": item.String()}).Debug("Dropping junk cue")
		}
	}

	subtitles.Items = kept

	return nil
}

// timestamp formats the duration as HH:MM:SS.mmm; the milliseconds matter, release placeholders sit on round values.
func timestamp(d time.Duration) string {
	return fmt.Sprintf("%02d:%02d:%02d.%03d", int(d.Hours()), int(d.Minutes())%60, int(d.Seconds())%60,
		int(d.Milliseconds())%1000)
}
