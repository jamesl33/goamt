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
	"strings"
	"time"
	"unicode"

	"github.com/asticode/go-astisub"
)

// minCueDuration is the shortest a cue may be on screen; shorter cues are extended, up to the start of the next cue.
const minCueDuration = 1500 * time.Millisecond

// merge keeps every base cue, and every extra cue which says something the cues it overlaps don't. Those are moved to
// start where the overlapped base cues end, and run for at least 'minCueDuration' (up to the next base cue), so that
// both show. Cues shorter than 'minCueDuration' are then extended. The base subtitles are modified in place and
// returned.
func merge(base, extra *astisub.Subtitles) *astisub.Subtitles {
	unique := astisub.NewSubtitles()

	var cursor time.Duration

	for _, item := range extra.Items {
		overlapped := overlapping(item, base.Items)
		if len(overlapped) == 0 {
			unique.Items = append(unique.Items, item)
			continue
		}

		if covered(item, overlapped) {
			continue
		}

		start := max(overlapped[len(overlapped)-1].EndAt, cursor)
		end := max(item.EndAt, start+minCueDuration)

		for _, other := range base.Items {
			if other.StartAt >= start && other.StartAt < end {
				end = other.StartAt
			}
		}

		if end <= start {
			continue
		}

		item.StartAt, item.EndAt = start, end
		cursor = end

		unique.Items = append(unique.Items, item)
	}

	base.Merge(unique)
	base.Order()
	extendShort(base.Items)

	return base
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

// overlapping returns the others which overlap the item in time, items which only touch don't overlap.
func overlapping(item *astisub.Item, others []*astisub.Item) []*astisub.Item {
	var overlapped []*astisub.Item

	for _, other := range others {
		if item.StartAt < other.EndAt && other.StartAt < item.EndAt {
			overlapped = append(overlapped, other)
		}
	}

	return overlapped
}

// covered reports whether every word of the item is in one of the others.
func covered(item *astisub.Item, others []*astisub.Item) bool {
	have := make(map[string]struct{})

	for _, other := range others {
		for _, w := range words(other) {
			have[w] = struct{}{}
		}
	}

	for _, w := range words(item) {
		_, ok := have[w]
		if !ok {
			return false
		}
	}

	return true
}

// words returns the item's lowercase words without punctuation.
func words(item *astisub.Item) []string {
	var text []string

	for _, line := range item.Lines {
		for _, lineItem := range line.Items {
			text = append(text, lineItem.Text)
		}
	}

	return strings.FieldsFunc(strings.ToLower(strings.Join(text, " ")), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}
