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

package utils

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
)

// LoudnormStats - Represents the raw stats from the first pass with the loudnorm filter which will be used in the
// second pass.
type LoudnormStats struct {
	MeasuredI         string `json:"input_i"`
	MeasuredTP        string `json:"input_tp"`
	MeasuredLRA       string `json:"input_lra"`
	MeasuredThreshold string `json:"input_thresh"`
	TargetOffset      string `json:"target_offset"`
}

// NewLoudnormStats - Parse the loudnorm stats, which are the last JSON object in the provided ffmpeg output.
func NewLoudnormStats(output []byte) (*LoudnormStats, error) {
	start := bytes.LastIndex(output, []byte("{"))
	if start == -1 {
		return nil, errors.New("failed to find loudnorm stats in 'ffmpeg' output")
	}

	var lns LoudnormStats

	err := json.NewDecoder(bytes.NewReader(output[start:])).Decode(&lns)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal loudnorm stats: %w", err)
	}

	return &lns, nil
}
