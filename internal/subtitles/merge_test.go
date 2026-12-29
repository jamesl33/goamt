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
		name                string
		embedded, generated *astisub.Subtitles
		expected            []*astisub.Item
	}

	tests := []*test{
		{
			name:      "NoOverlap",
			embedded:  subs(item(10, 12, "e")),
			generated: subs(item(0, 2, "g")),
			expected:  []*astisub.Item{item(0, 2, "g"), item(10, 12, "e")},
		},
		{
			name:      "PartialOverlapDropped",
			embedded:  subs(item(10, 12, "e")),
			generated: subs(item(11, 14, "g")),
			expected:  []*astisub.Item{item(10, 12, "e")},
		},
		{
			name:      "ContainedDropped",
			embedded:  subs(item(10, 20, "e")),
			generated: subs(item(12, 14, "g")),
			expected:  []*astisub.Item{item(10, 20, "e")},
		},
		{
			name:      "TouchingKept",
			embedded:  subs(item(10, 12, "e")),
			generated: subs(item(12, 14, "g")),
			expected:  []*astisub.Item{item(10, 12, "e"), item(12, 14, "g")},
		},
		{
			name:      "EmbeddedEmpty",
			embedded:  subs(),
			generated: subs(item(1, 3, "g")),
			expected:  []*astisub.Item{item(1, 3, "g")},
		},
		{
			name:      "GeneratedEmpty",
			generated: subs(),
			embedded:  subs(item(1, 3, "e")),
			expected:  []*astisub.Item{item(1, 3, "e")},
		},
		{
			name:      "ShortExtended",
			generated: subs(),
			embedded:  subs(&astisub.Item{StartAt: 10 * time.Second, EndAt: 10*time.Second + 66*time.Millisecond}),
			expected:  []*astisub.Item{{StartAt: 10 * time.Second, EndAt: 11*time.Second + 500*time.Millisecond}},
		},
		{
			name:      "ShortExtendedToNext",
			generated: subs(),
			embedded: subs(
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
			actual := merge(test.embedded, test.generated)
			if !reflect.DeepEqual(actual.Items, test.expected) {
				t.Fatalf("Expected %v but got %v", test.expected, actual)
			}
		})
	}
}
