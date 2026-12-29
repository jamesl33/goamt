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
	"fmt"
	"os/exec"
	"runtime"

	"github.com/jamesl33/goamt/value"

	"github.com/apex/log"
)

// TranscodeFile - Use ffmpeg to transcode the file at the provided path on the given AMD GPU (VAAPI decode/encode via
// /dev/dri/renderD<128+gpu>), note that the resulting file will have the
// '.transcoding.mp4' extension.
func TranscodeFile(path string, gpu int) error {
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

// firstPass - Run the first pass, this doesn't perform any transcoding; it simply gets the loudnorm stats which will be
// used in the second pass the achieve the best normalisation results.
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

	setProcessAttributes(command)

	fields := log.Fields{
		"path":    path,
		"command": command.String(),
	}

	log.WithFields(fields).Debugf("Running first pass")

	output, err := combinedOutput(command)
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

// secondPass - Run the second pass transcoding the input file using the loudnorm stats from the first pass.
func secondPass(path string, lns *LoudnormStats, gpu int) error {
	command := exec.Command(
		"ffmpeg",
		"-y",
		"-hwaccel", "vaapi",
		"-hwaccel_device", fmt.Sprintf("/dev/dri/renderD%d", 128+gpu),
		"-hwaccel_output_format", "vaapi",
		"-i",
		path,
		"-map_chapters", "-1",
		"-map_metadata", "-1",
		"-metadata:s:a", "language=eng",
		"-metadata:s:v", "language=eng",
		"-sn",
		"-profile:v", "high",
		"-level:v", "40",
		"-acodec", "aac",
		"-vcodec", "h264_vaapi",
		"-qp", "23",
		"-af",
		fmt.Sprintf(
			"loudnorm=linear=true:measured_i=%s:measured_tp=%s:measured_lra=%s:measured_thresh=%s:offset=%s",
			lns.MeasuredI,
			lns.MeasuredTP,
			lns.MeasuredLRA,
			lns.MeasuredThreshold,
			lns.TargetOffset,
		),
		ReplaceExtension(path, value.TranscodingExtension),
	)

	setProcessAttributes(command)

	fields := log.Fields{
		"path":    path,
		"command": command.String(),
	}

	log.WithFields(fields).Debugf("Running second pass")

	output, err := combinedOutput(command)
	if err != nil {
		log.Errorf("%s", output)
		return fmt.Errorf("failed to run 'ffmpeg': %w", err)
	}

	return nil
}

// combinedOutput - Run the command, pinning the goroutine to its OS thread; 'Pdeathsig' fires when the thread which
// started the process exits, which would otherwise kill ffmpeg when the runtime retires an idle thread.
func combinedOutput(command *exec.Cmd) ([]byte, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	return command.CombinedOutput()
}
