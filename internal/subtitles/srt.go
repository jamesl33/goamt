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
	"bytes"
	"fmt"
	"os"

	"github.com/asticode/go-astisub"
)

// readSRT - Read the cues from the SRT file at the provided path.
func readSRT(path string) (*astisub.Subtitles, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open subtitles: %w", err)
	}

	defer file.Close()

	parsed, err := astisub.ReadFromSRT(file)
	if err != nil {
		return nil, fmt.Errorf("failed to parse subtitles: %w", err)
	}

	return parsed, nil
}

// writeSRT - Write the subtitles to an SRT file, nothing is written when there are no cues.
func writeSRT(path string, subtitles *astisub.Subtitles) error {
	if len(subtitles.Items) == 0 {
		return nil
	}

	var buffer bytes.Buffer

	err := subtitles.WriteToSRT(&buffer)
	if err != nil {
		return fmt.Errorf("failed to serialise subtitles: %w", err)
	}

	return os.WriteFile(path, buffer.Bytes(), 0o644)
}
