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
	"strings"
	"unicode"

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

	dedupe(subtitles)

	return subtitles, nil
}

// minSimilarity is the word overlap at which two cues which share screen time are the same line; the margin below
// 1 allows for the small wording differences between streams, and a miss only keeps a duplicate.
const minSimilarity = 0.8

// dedupe removes cues which overlap in time with an earlier cue and say the same thing. Multiple English streams repeat
// cues with slightly different timings and extras (e.g. sound descriptions or speaker names). The first one is kept.
func dedupe(subtitles *astisub.Subtitles) {
	unique := subtitles.Items[:0]

	for _, item := range subtitles.Items {
		if !duplicatesAny(item, unique) {
			unique = append(unique, item)
		}
	}

	subtitles.Items = unique
}

// duplicatesAny reports whether the item overlaps in time with, and is similar to, any of the others.
func duplicatesAny(item *astisub.Item, others []*astisub.Item) bool {
	words := wordSet(item.String())

	for i := len(others) - 1; i >= 0; i-- {
		other := others[i]
		if item.StartAt < other.EndAt && other.StartAt < item.EndAt && similarity(words, wordSet(other.String())) >= minSimilarity {
			return true
		}
	}

	return false
}

// wordSet returns the set of lower case words in the text.
func wordSet(text string) map[string]bool {
	set := make(map[string]bool)

	for _, word := range strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}) {
		set[word] = true
	}

	return set
}

// similarity is the overlap coefficient of the word sets: the shared words as a fraction of the smaller set, so a cue
// is a duplicate of one which only adds a speaker name or sound description. Empty sets are never similar.
func similarity(a, b map[string]bool) float64 {
	smaller := min(len(a), len(b))
	if smaller == 0 {
		return 0
	}

	var shared int

	for word := range a {
		if b[word] {
			shared++
		}
	}

	return float64(shared) / float64(smaller)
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
