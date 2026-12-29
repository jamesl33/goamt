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

func TestChunks(t *testing.T) {
	short := chunks(chunkLength)
	if len(short) != 1 || short[0].keepFrom != 0 || short[0].keepTo <= 1000*time.Hour {
		t.Fatalf("Expected a single unbounded chunk but got %v", short)
	}

	// Every point must be owned by exactly one chunk, and that chunk must cover it
	duration := 4 * time.Hour
	all := chunks(duration)

	for at := time.Duration(0); at < duration; at += 700 * time.Millisecond {
		owners := 0

		for _, c := range all {
			if at < c.keepFrom || at >= c.keepTo {
				continue
			}

			owners++

			if at < c.start || at >= c.start+c.length {
				t.Fatalf("Chunk %v owns %v but does not cover it", c, at)
			}
		}

		if owners != 1 {
			t.Fatalf("Expected exactly one owner for %v but got %d", at, owners)
		}
	}

	last := all[len(all)-1]
	if last.start+last.length < duration {
		t.Fatalf("Expected the last chunk to reach %v but it ends at %v", duration, last.start+last.length)
	}
}

func TestChunkOwned(t *testing.T) {
	c := chunk{start: 50 * time.Second, length: chunkLength, keepFrom: 55 * time.Second, keepTo: 105 * time.Second}

	// Local 2s => 52s (before keepFrom, dropped), local 10s => 60s (kept)
	actual := c.owned(subs(item(2, 4, "drop"), item(10, 12, "keep")))
	expected := []*astisub.Item{item(60, 62, "keep")}

	if !reflect.DeepEqual(actual.Items, expected) {
		t.Fatalf("Expected %v but got %v", expected, actual)
	}
}
