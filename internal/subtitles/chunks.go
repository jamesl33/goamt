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

const (
	// chunkLength is the length of audio given to each whisper run; whisper detects the language once per run, so
	// shorter chunks follow language changes more closely.
	chunkLength = 60 * time.Second

	// chunkOverlap is the overlap between consecutive chunks, giving the model context either side of a cut.
	chunkOverlap = 10 * time.Second
)

// chunk is a section of audio to run whisper on, only cues starting in [keepFrom, keepTo) belong to this chunk.
type chunk struct {
	start, length    time.Duration
	keepFrom, keepTo time.Duration
}

// chunks splits the duration into overlapping chunks; the first chunk owns from zero and the last owns to the end,
// otherwise the cut between two chunks is the midpoint of their overlap.
func chunks(duration time.Duration) []chunk {
	step := chunkLength - chunkOverlap

	count := 1
	if duration > chunkLength {
		count += int((duration - chunkLength + step - 1) / step)
	}

	const unbounded = time.Duration(1<<63 - 1)

	result := make([]chunk, 0, count)

	for i := 0; i < count; i++ {
		c := chunk{start: time.Duration(i) * step, length: chunkLength, keepTo: unbounded}

		if i > 0 {
			c.keepFrom = c.start + chunkOverlap/2
		}

		if i < count-1 {
			c.keepTo = time.Duration(i+1)*step + chunkOverlap/2
		}

		result = append(result, c)
	}

	return result
}

// owned shifts the subtitles from the chunk's local time to media time, keeping those which start in its region.
func (c chunk) owned(subtitles *astisub.Subtitles) *astisub.Subtitles {
	subtitles.Add(c.start)

	owned := astisub.NewSubtitles()

	for _, item := range subtitles.Items {
		if item.StartAt >= c.keepFrom && item.StartAt < c.keepTo {
			owned.Items = append(owned.Items, item)
		}
	}

	return owned
}
