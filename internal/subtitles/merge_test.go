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
	"reflect"
	"testing"
	"time"

	"github.com/asticode/go-astisub"
)

func item(start, end int, text string) *astisub.Item {
	return &astisub.Item{
		StartAt: time.Duration(start) * time.Second,
		EndAt:   time.Duration(end) * time.Second,
		Lines:   []astisub.Line{{Items: []astisub.LineItem{{Text: text}}}},
	}
}

func subs(items ...*astisub.Item) *astisub.Subtitles {
	subtitles := astisub.NewSubtitles()
	subtitles.Items = items

	return subtitles
}

func TestMerge(t *testing.T) {
	type test struct {
		name        string
		base, extra *astisub.Subtitles
		expected    []*astisub.Item
	}

	tests := []*test{
		{
			name:     "NoOverlap",
			base:     subs(item(10, 12, "e")),
			extra:    subs(item(0, 2, "g")),
			expected: []*astisub.Item{item(0, 2, "g"), item(10, 12, "e")},
		},
		{
			name:     "PartialOverlapMovedAfter",
			base:     subs(item(10, 12, "e")),
			extra:    subs(item(11, 14, "g")),
			expected: []*astisub.Item{item(10, 12, "e"), item(12, 14, "g")},
		},
		{
			name:  "ContainedMovedAfterAndExtended",
			base:  subs(item(10, 20, "e")),
			extra: subs(item(12, 14, "g")),
			expected: []*astisub.Item{
				item(10, 20, "e"),
				{StartAt: 20 * time.Second, EndAt: 21*time.Second + 500*time.Millisecond, Lines: item(0, 0, "g").Lines},
			},
		},
		{
			name:     "SameWordsDropped",
			base:     subs(item(10, 12, "Is there a problem, officer?")),
			extra:    subs(item(11, 14, "is there a problem officer")),
			expected: []*astisub.Item{item(10, 12, "Is there a problem, officer?")},
		},
		{
			name:  "MovedAfterAllOverlapped",
			base:  subs(item(10, 11, "Get out."), item(11, 13, "Is there a problem, officer?")),
			extra: subs(item(10, 16, "get out yes there is")),
			expected: []*astisub.Item{
				item(10, 11, "Get out."),
				item(11, 13, "Is there a problem, officer?"),
				item(13, 16, "get out yes there is"),
			},
		},
		{
			name:     "ClippedToNextEmbedded",
			base:     subs(item(10, 12, "e"), item(14, 15, "f"), item(16, 18, "h")),
			extra:    subs(item(14, 16, "g")),
			expected: []*astisub.Item{item(10, 12, "e"), item(14, 15, "f"), item(15, 16, "g"), item(16, 18, "h")},
		},
		{
			name:     "TouchingKept",
			base:     subs(item(10, 12, "e")),
			extra:    subs(item(12, 14, "g")),
			expected: []*astisub.Item{item(10, 12, "e"), item(12, 14, "g")},
		},
		{
			name:     "EmbeddedEmpty",
			base:     subs(),
			extra:    subs(item(1, 3, "g")),
			expected: []*astisub.Item{item(1, 3, "g")},
		},
		{
			name:     "GeneratedEmpty",
			extra:    subs(),
			base:     subs(item(1, 3, "e")),
			expected: []*astisub.Item{item(1, 3, "e")},
		},
		{
			name:     "ShortExtended",
			extra:    subs(),
			base:     subs(&astisub.Item{StartAt: 10 * time.Second, EndAt: 10*time.Second + 66*time.Millisecond}),
			expected: []*astisub.Item{{StartAt: 10 * time.Second, EndAt: 11*time.Second + 500*time.Millisecond}},
		},
		{
			name:  "ShortExtendedToNext",
			extra: subs(),
			base: subs(
				&astisub.Item{StartAt: 10 * time.Second, EndAt: 10*time.Second + 66*time.Millisecond},
				&astisub.Item{StartAt: 10*time.Second + 500*time.Millisecond, EndAt: 13 * time.Second},
			),
			expected: []*astisub.Item{
				{StartAt: 10 * time.Second, EndAt: 10*time.Second + 500*time.Millisecond},
				{StartAt: 10*time.Second + 500*time.Millisecond, EndAt: 13 * time.Second},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			actual := merge(test.base, test.extra)
			if !reflect.DeepEqual(actual.Items, test.expected) {
				t.Fatalf("Expected %v but got %v", test.expected, actual)
			}
		})
	}
}
