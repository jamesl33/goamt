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
	"time"

	"github.com/asticode/go-astisub"
)

// minCueDuration is the shortest a cue may be on screen; shorter cues are extended, up to the start of the next cue.
const minCueDuration = 1500 * time.Millisecond

// merge unions by time: every embedded cue is kept, generated cues are only added where no embedded cue overlaps.
// Cues shorter than 'minCueDuration' are then extended. The embedded subtitles are modified in place and returned.
func merge(embedded, generated *astisub.Subtitles) *astisub.Subtitles {
	unique := astisub.NewSubtitles()

	for _, item := range generated.Items {
		if !overlapsAny(item, embedded.Items) {
			unique.Items = append(unique.Items, item)
		}
	}

	embedded.Merge(unique)
	extendShort(embedded.Items)

	return embedded
}

// extendShort extends cues shorter than 'minCueDuration' without running into the next cue; the items must be ordered.
func extendShort(items []*astisub.Item) {
	for i, item := range items {
		if item.EndAt-item.StartAt >= minCueDuration {
			continue
		}

		end := item.StartAt + minCueDuration
		if i+1 < len(items) && items[i+1].StartAt < end {
			end = items[i+1].StartAt
		}

		if end > item.EndAt {
			item.EndAt = end
		}
	}
}

// overlapsAny reports whether the item overlaps any of the others in time, items which only touch don't overlap.
func overlapsAny(item *astisub.Item, others []*astisub.Item) bool {
	for _, other := range others {
		if item.StartAt < other.EndAt && other.StartAt < item.EndAt {
			return true
		}
	}

	return false
}
