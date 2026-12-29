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
	"fmt"
	"os/exec"
	"runtime"
	"strconv"

	"github.com/jamesl33/goamt/internal/process"

	"github.com/apex/log"
	"github.com/asticode/go-astisub"
)

// translateAudio translates the audio to English with a single whisper run over the whole file, 'base' is the path
// prefix for the temporary files.
func translateAudio(path, base, model string, gpu int) (*astisub.Subtitles, error) {
	wav := base + ".wav"

	command := exec.Command(
		"ffmpeg", "-y", "-v", "error",
		"-i", path,
		"-vn", "-ar", "16000", "-ac", "1",
		wav,
	)

	process.SetAttributes(command)

	output, err := process.CombinedOutput(command)
	if err != nil {
		log.Errorf("%s", output)
		return nil, fmt.Errorf("failed to run 'ffmpeg': %w", err)
	}

	command = exec.Command(
		"whisper-cli",
		"-m", model,
		"-l", "auto",
		"-tr",
		"-osrt",
		// Whisper's default segments span several sentences, short cues keep the timing close to the words
		"-ml", "42", "-sow",
		"-of", base,
	)

	// The GPU index is ignored on macOS (see ffmpeg.Transcode), there is only one
	if runtime.GOOS != "darwin" {
		command.Args = append(command.Args, "-dev", strconv.Itoa(gpu))
	}

	command.Args = append(command.Args, wav)

	process.SetAttributes(command)

	log.WithFields(log.Fields{"path": path, "command": command.String()}).Debugf("Running whisper")

	output, err = process.CombinedOutput(command)
	if err != nil {
		log.Errorf("%s", output)
		return nil, fmt.Errorf("failed to run 'whisper-cli': %w", err)
	}

	return readSRT(base + ".srt")
}
