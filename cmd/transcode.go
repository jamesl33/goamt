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
	"path/filepath"
	"runtime"

	"github.com/jamesl33/goamt/database"
	"github.com/jamesl33/goamt/internal/file"
	"github.com/jamesl33/goamt/internal/flags"
	"github.com/jamesl33/goamt/internal/ollama"
	"github.com/jamesl33/goamt/internal/sqlite"
	"github.com/jamesl33/goamt/value"

	"github.com/apex/log"
	"github.com/pkg/errors"
	"github.com/spf13/cobra"
	"golang.org/x/sync/errgroup"
)

// transcodeOptions encapsulates the options for the transcode sub-command.
var transcodeOptions = struct {
	database, path, whisperModel, ollamaModel string
	entries, threads                          int
}{}

// transcodeCommand is the transcode sub-command, used to transcode a number of entries in the goamt database.
var transcodeCommand = &cobra.Command{
	RunE:  transcode,
	Short: "Concurrently transcode a number of files",
	Use:   "transcode",
}

// init initializes the flags/arguments for the transcode sub-command.
func init() {
	transcodeCommand.Flags().StringVarP(
		&transcodeOptions.database,
		"database",
		"d",
		"",
		"path to a goamt SQLite database",
	)

	transcodeCommand.Flags().StringVarP(
		&transcodeOptions.path,
		"path",
		"p",
		"",
		"path to a media library",
	)

	flags.PositiveIntVarP(
		transcodeCommand.Flags(),
		&transcodeOptions.entries,
		"entries",
		"e",
		runtime.NumCPU(),
		"the number of entries to transcode, defaults to the number of vCPUs",
	)

	flags.PositiveIntVarP(
		transcodeCommand.Flags(),
		&transcodeOptions.threads,
		"threads",
		"t",
		2,
		"the number of AMD GPUs to use (one transcode per GPU), defaults to 2",
	)

	transcodeCommand.Flags().StringVar(
		&transcodeOptions.whisperModel,
		"whisper-model",
		defaultWhisperModel(),
		"path to a whisper.cpp ggml model used to write an English '.en.srt' next to each transcoded file",
	)

	transcodeCommand.Flags().StringVar(
		&transcodeOptions.ollamaModel,
		"ollama-model",
		defaultOllamaModel(),
		"Ollama model used to drop adverts/rip credits from embedded subtitles, the instance is located via OLLAMA_HOST",
	)

	markFlagRequired(transcodeCommand, "database")
	markFlagRequired(transcodeCommand, "path")
}

// defaultWhisperModel returns the default whisper.cpp model path, 'ggml-large-v3.bin' in the user's whisper data directory.
func defaultWhisperModel() string {
	const name = "ggml-large-v3.bin"

	home, err := os.UserHomeDir()
	if err != nil {
		return name
	}

	return filepath.Join(home, ".local", "share", "whisper", name)
}

// defaultOllamaModel returns the default Ollama model, which can be overridden using 'GOAMT_OLLAMA_MODEL'.
func defaultOllamaModel() string {
	model := os.Getenv("GOAMT_OLLAMA_MODEL")
	if model == "" {
		return "gemma4:12b"
	}

	return model
}

// transcode runs the transcode sub-command, this will transcode a number of entries in the SQLite database then update
// the transcoded timestamp (to avoid re-transcoding).
func transcode(_ *cobra.Command, _ []string) error {
	group, ctx := errgroup.WithContext(signalHandler())
	group.SetLimit(transcodeOptions.threads)

	// Each running job holds one GPU index, so no GPU runs more than one transcode at a time.
	gpus := make(chan int, transcodeOptions.threads)
	for gpu := 0; gpu < transcodeOptions.threads; gpu++ {
		gpus <- gpu
	}

	judge, err := ollama.New(transcodeOptions.ollamaModel)
	if err != nil {
		return errors.Wrap(err, "failed to create ollama client")
	}

	db, err := database.Open(transcodeOptions.database)
	if err != nil {
		return errors.Wrap(err, "failed to open SQLite database")
	}

	entries, err := beginTranscoding(db, transcodeOptions.entries)
	if err != nil {
		return err
	}

	// Entries which aren't transcoded (interrupted, or another entry failed) have their jobs reverted when the database
	// is next opened.
	for _, entry := range entries {
		entry := entry

		group.Go(func() error {
			if ctx.Err() != nil {
				return nil
			}

			gpu := <-gpus
			defer func() { gpus <- gpu }()

			return transcodeEntry(db, entry, gpu, judge)
		})
	}

	err = group.Wait()
	if err != nil {
		return errors.Wrap(err, "failed to transcode entries")
	}

	err = db.Close()
	if err != nil {
		return errors.Wrap(err, "failed to close database")
	}

	return nil
}

// beginTranscoding begins transcoding up to 'count' entries, removing entries which no longer exist.
func beginTranscoding(db *database.Database, count int) ([]value.Entry, error) {
	entries := make([]value.Entry, 0, count)

	for len(entries) != count {
		entry, err := db.BeginTranscoding()
		if errors.Is(err, sqlite.ErrQueryReturnedNoRows) {
			break
		}

		if err != nil {
			return nil, errors.Wrap(err, "failed to get transcode entry")
		}

		if file.Exists(entry.Path) {
			entries = append(entries, entry)
			continue
		}

		log.WithFields(entry).Warn("Found an entry that no longer exists, will remove")

		err = db.Remove(entry)
		if err != nil {
			return nil, errors.Wrap(err, "failed to remove entry")
		}
	}

	return entries, nil
}
