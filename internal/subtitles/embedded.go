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
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"

	"github.com/jamesl33/goamt/internal/process"
	"github.com/jamesl33/goamt/internal/slices"

	"github.com/apex/log"
	"github.com/asticode/go-astisub"
)

// bitmapCodecs lists the subtitle codecs which are images rather than text, these can't be converted to SRT.
var bitmapCodecs = []string{"hdmv_pgs_subtitle", "dvd_subtitle", "dvb_subtitle", "xsub"}

// stream is a subtitle stream as reported by 'ffprobe'.
type stream struct {
	Index     int    `json:"index"`
	CodecName string `json:"codec_name"`
	Tags      struct {
		Language string `json:"language"`
	} `json:"tags"`
}

// extractEmbedded extracts every English text subtitle stream; forced tracks are included since that is where
// translations of made-up languages usually live.
func extractEmbedded(path, dir string) (*astisub.Subtitles, error) {
	streams, err := subtitleStreams(path)
	if err != nil {
		return nil, err
	}

	subtitles := astisub.NewSubtitles()

	for _, stream := range streams {
		if !isEnglishText(stream.Tags.Language, stream.CodecName) {
			continue
		}

		out := filepath.Join(dir, fmt.Sprintf("embedded-%d.srt", stream.Index))

		command := exec.Command("ffmpeg", "-y", "-v", "error", "-i", path, "-map", fmt.Sprintf("0:%d", stream.Index), out)

		process.SetAttributes(command)

		output, err := process.CombinedOutput(command)
		if err != nil {
			log.Errorf("%s", output)
			return nil, fmt.Errorf("failed to run 'ffmpeg': %w", err)
		}

		extracted, err := readSRT(out)
		if err != nil {
			return nil, err
		}

		subtitles.Merge(extracted)
	}

	return subtitles, nil
}

// subtitleStreams lists the subtitle streams in the media file.
func subtitleStreams(path string) ([]stream, error) {
	command := exec.Command(
		"ffprobe",
		"-v", "error",
		"-select_streams", "s",
		"-show_entries", "stream=index,codec_name:stream_tags=language",
		"-of", "json",
		path,
	)

	process.SetAttributes(command)

	output, err := process.CombinedOutput(command)
	if err != nil {
		log.Errorf("%s", output)
		return nil, fmt.Errorf("failed to run 'ffprobe': %w", err)
	}

	var probe struct {
		Streams []stream `json:"streams"`
	}

	err = json.Unmarshal(output, &probe)
	if err != nil {
		return nil, fmt.Errorf("failed to parse 'ffprobe' output: %w", err)
	}

	return probe.Streams, nil
}

// isEnglishText reports whether a subtitle stream is English text. Matroska defaults an unset language to English, and
// ffprobe reports that as no language tag at all.
func isEnglishText(language, codec string) bool {
	return (language == "" || language == "eng") && !slices.ContainsString(bitmapCodecs, codec)
}
