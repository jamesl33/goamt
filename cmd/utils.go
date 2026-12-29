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

package cmd

import (
	"os"

	"github.com/jamesl33/goamt/database"
	"github.com/jamesl33/goamt/internal/ffmpeg"
	"github.com/jamesl33/goamt/internal/file"
	"github.com/jamesl33/goamt/internal/ollama"
	"github.com/jamesl33/goamt/internal/subtitles"
	"github.com/jamesl33/goamt/value"

	"github.com/apex/log"
	"github.com/pkg/errors"
	"github.com/spf13/cobra"
)

// markFlagRequired marks the provided flag as required panicking if it was not found.
func markFlagRequired(command *cobra.Command, flag string) {
	err := command.MarkFlagRequired(flag)
	if err != nil {
		panic(err)
	}
}

// transcodeFunc is the function used to transcode entries, used to allow unit testing.
var transcodeFunc = ffmpeg.Transcode

// subtitlesFunc is the function used to generate subtitles for entries, used to allow unit testing.
var subtitlesFunc = subtitles.Generate

// upsertEntry updates the hash for the provided entry then upserts it into the SQLite database.
func upsertEntry(db *database.Database, entry value.Entry) error {
	var err error
	entry.Hash, err = file.Hash(entry.Path)
	if err != nil {
		return err
	}

	return db.Upsert(entry)
}

// transcodeEntry transcodes the provided entry on the GPU matching the worker index, note that this entry should
// already exist in the provided database.
func transcodeEntry(db *database.Database, entry value.Entry, gpu int) error {
	log.WithFields(entry).Info("Beginning job to transcode entry")

	err := transcodeFunc(entry.Path, gpu)
	if err != nil {
		return errors.Wrap(err, "failed to transcode file")
	}

	// Run on the transcoded file (timestamps may change during transcoding), before the source is removed
	if transcodeOptions.whisperModel != "" {
		// Assigned via a local, as a nil *Ollama stored in the interface would not be nil.
		var judge subtitles.Judge
		if transcodeOptions.ollamaModel != "" {
			client, err := ollama.New(transcodeOptions.ollamaModel)
			if err != nil {
				return errors.Wrap(err, "failed to create ollama client")
			}

			judge = client
		}

		err = subtitlesFunc(entry.Path, file.ReplaceExtension(entry.Path, value.TranscodingExtension), gpu,
			transcodeOptions.whisperModel, judge)
		if err != nil {
			return errors.Wrap(err, "failed to generate subtitles")
		}
	}

	err = os.Remove(entry.Path)
	if err != nil {
		return errors.Wrap(err, "failed to remove source file")
	}

	err = os.Rename(file.ReplaceExtension(entry.Path, value.TranscodingExtension),
		file.ReplaceExtension(entry.Path, value.TargetExtension))
	if err != nil {
		return errors.Wrap(err, "failed to rename transcoded file")
	}

	entry.Path = file.ReplaceExtension(entry.Path, value.TargetExtension)
	return db.CompleteTranscoding(entry)
}
