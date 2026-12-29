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

package ffmpeg

import "testing"

func TestNewLoudnormStats(t *testing.T) {
	output := []byte("[Parsed_loudnorm_0 @ 0x1] \n{\n\t\"input_i\" : \"-20.1\",\n\t\"input_tp\" : \"-3.0\",\n" +
		"\t\"input_lra\" : \"5.0\",\n\t\"input_thresh\" : \"-30.2\",\n\t\"target_offset\" : \"0.4\"\n}\n" +
		"[out#0/null] video:0kB audio:0kB\n")

	expected := LoudnormStats{
		MeasuredI:         "-20.1",
		MeasuredTP:        "-3.0",
		MeasuredLRA:       "5.0",
		MeasuredThreshold: "-30.2",
		TargetOffset:      "0.4",
	}

	lns, err := NewLoudnormStats(output)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if *lns != expected {
		t.Fatalf("expected %+v, got %+v", expected, *lns)
	}
}

func TestNewLoudnormStatsInvalid(t *testing.T) {
	for _, output := range []string{"", "short", "{ not json"} {
		_, err := NewLoudnormStats([]byte(output))
		if err == nil {
			t.Fatalf("expected an error for %q", output)
		}
	}
}
