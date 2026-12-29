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
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/jamesl33/goamt/utils"

	"github.com/apex/log"
	"github.com/asticode/go-astisub"
)

// translateAudio - Translate the audio to English, one overlapping chunk at a time so that each chunk has its
// language detected independently.
func translateAudio(path, dir, model string, gpu int) (*astisub.Subtitles, error) {
	duration, err := mediaDuration(path)
	if err != nil {
		return nil, err
	}

	subtitles := astisub.NewSubtitles()

	for i, chunk := range chunks(duration) {
		translated, err := translateChunk(path, filepath.Join(dir, strconv.Itoa(i)), model, gpu, chunk)
		if err != nil {
			return nil, err
		}

		subtitles.Merge(chunk.owned(translated))
	}

	return subtitles, nil
}

// translateChunk - Extract the chunk's audio then run whisper on it, 'base' is the path prefix for the temporary files.
func translateChunk(path, base, model string, gpu int, c chunk) (*astisub.Subtitles, error) {
	wav := base + ".wav"

	command := exec.Command(
		"ffmpeg", "-y", "-v", "error",
		"-ss", seconds(c.start),
		"-t", seconds(c.length),
		"-i", path,
		"-vn", "-ar", "16000", "-ac", "1",
		wav,
	)

	utils.SetProcessAttributes(command)

	output, err := utils.CombinedOutput(command)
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
		"-of", base,
		"-dev", strconv.Itoa(gpu),
		wav,
	)

	utils.SetProcessAttributes(command)

	log.WithFields(log.Fields{"path": path, "command": command.String()}).Debugf("Running whisper")

	output, err = utils.CombinedOutput(command)
	if err != nil {
		log.Errorf("%s", output)
		return nil, fmt.Errorf("failed to run 'whisper-cli': %w", err)
	}

	return readSRT(base + ".srt")
}

// mediaDuration - Get the duration of the media file.
func mediaDuration(path string) (time.Duration, error) {
	command := exec.Command("ffprobe", "-v", "error", "-show_entries", "format=duration", "-of", "csv=p=0", path)

	utils.SetProcessAttributes(command)

	output, err := utils.CombinedOutput(command)
	if err != nil {
		log.Errorf("%s", output)
		return 0, fmt.Errorf("failed to run 'ffprobe': %w", err)
	}

	value, err := strconv.ParseFloat(strings.TrimSpace(string(output)), 64)
	if err != nil {
		return 0, fmt.Errorf("failed to parse duration: %w", err)
	}

	return time.Duration(value * float64(time.Second)), nil
}

// seconds - Format the duration as fractional seconds for ffmpeg.
func seconds(d time.Duration) string {
	return strconv.FormatFloat(d.Seconds(), 'f', 3, 64)
}
