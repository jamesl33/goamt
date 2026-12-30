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

import (
	"fmt"
	"os/exec"
	"runtime"

	"github.com/jamesl33/goamt/internal/file"
	"github.com/jamesl33/goamt/internal/process"
	"github.com/jamesl33/goamt/value"

	"github.com/apex/log"
)

// Transcode uses ffmpeg to transcode the file at the provided path on the given AMD GPU (VAAPI decode/encode via
// /dev/dri/renderD<128+gpu>), note that the resulting file will have the
// '.transcoding.mp4' extension.
func Transcode(path string, gpu int) error {
	lns, err := firstPass(path)
	if err != nil {
		return fmt.Errorf("failed to run first pass: %w", err)
	}

	err = secondPass(path, lns, gpu)
	if err != nil {
		return fmt.Errorf("failed to run second pass: %w", err)
	}

	return nil
}

// firstPass runs the first pass, this doesn't perform any transcoding; it simply gets the loudnorm stats which will be
// used in the second pass to achieve the best normalisation results.
func firstPass(path string) (*LoudnormStats, error) {
	command := exec.Command(
		"ffmpeg",
		"-i",
		path,
		"-hide_banner",
		"-vn",
		"-af",
		"loudnorm=print_format=json",
		"-f",
		"null",
		"-",
	)

	process.SetAttributes(command)

	fields := log.Fields{
		"path":    path,
		"command": command.String(),
	}

	log.WithFields(fields).Debugf("Running first pass")

	output, err := process.CombinedOutput(command)
	if err != nil {
		log.Errorf("%s", output)
		return nil, fmt.Errorf("failed to run 'ffmpeg': %w", err)
	}

	lns, err := NewLoudnormStats(output)
	if err != nil {
		return nil, err
	}

	fields = log.Fields{
		"path":           path,
		"loudnorm_stats": lns,
	}

	log.WithFields(fields).Debugf("Completed first pass")

	return lns, nil
}

// hwArgs returns the hardware decode (input) and video encode (output) arguments for the current platform; VideoToolbox
// on macOS (the GPU index is unused), VAAPI elsewhere.
func hwArgs(gpu int) ([]string, []string) {
	if runtime.GOOS == "darwin" {
		in := []string{"-hwaccel", "videotoolbox"}
		// -q:v is VideoToolbox's constant quality scale (0-100, higher is better). Hardware encoders are less
		// efficient than x264, so this is set high to favour quality over file size.
		out := []string{"-vcodec", "h264_videotoolbox", "-q:v", "70"}

		return in, out
	}

	in := []string{
		"-hwaccel", "vaapi",
		"-hwaccel_device", fmt.Sprintf("/dev/dri/renderD%d", 128+gpu),
		"-hwaccel_output_format", "vaapi",
	}

	// -qp is a constant quantiser (lower is better); 20 favours quality over file size.
	out := []string{"-vcodec", "h264_vaapi", "-qp", "20"}

	return in, out
}

// secondPass runs the second pass transcoding the input file using the loudnorm stats from the first pass.
func secondPass(path string, lns *LoudnormStats, gpu int) error {
	hwIn, hwOut := hwArgs(gpu)

	args := []string{"-y"}
	args = append(args, hwIn...)
	args = append(args,
		"-i",
		path,
		"-map_chapters", "-1",
		"-map_metadata", "-1",
		"-metadata:s:a", "language=eng",
		"-metadata:s:v", "language=eng",
		"-sn",
		"-profile:v", "high",
		// Level 5.1 allows 4K input; level 4.0 caps out at 1080p.
		"-level:v", "51",
		// Move the moov atom to the front so the file can be seeked/streamed before fully downloaded.
		"-movflags", "+faststart",
		"-acodec", "aac",
		// 192k is transparent for stereo; native aac defaults to a lower bitrate, and 5.1 would be starved at
		// this rate, hence the downmix.
		"-b:a", "192k",
		"-ac", "2",
		// loudnorm resamples to 192kHz internally; resample back to avoid bloated output and player issues.
		"-ar", "48000",
		"-af",
		fmt.Sprintf(
			"loudnorm=linear=true:measured_i=%s:measured_tp=%s:measured_lra=%s:measured_thresh=%s:offset=%s",
			lns.MeasuredI,
			lns.MeasuredTP,
			lns.MeasuredLRA,
			lns.MeasuredThreshold,
			lns.TargetOffset,
		),
	)
	args = append(args, hwOut...)
	args = append(args, file.ReplaceExtension(path, value.TranscodingExtension))

	command := exec.Command("ffmpeg", args...)

	process.SetAttributes(command)

	fields := log.Fields{
		"path":    path,
		"command": command.String(),
	}

	log.WithFields(fields).Debugf("Running second pass")

	output, err := process.CombinedOutput(command)
	if err != nil {
		log.Errorf("%s", output)
		return fmt.Errorf("failed to run 'ffmpeg': %w", err)
	}

	return nil
}
