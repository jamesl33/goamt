# goamt

An automatic media transcoder written in Go, built for ease of management and performance.

- Tracks a media library in SQLite, detects renames by hash and never re-transcodes a file.
- Transcodes to H.264/AAC MP4 with hardware acceleration and EBU R128 loudness normalisation.
- Writes a cleaned English `.en.srt` next to each transcoded file.
- Recovers interrupted transcodes from a job table, so it is safe to run from cron/systemd.

## Requirements

- Go (see `go.mod`) to build.
- `ffmpeg` with VAAPI support (AMD GPUs on Linux).
- `ffprobe` and `whisper-cli` ([whisper.cpp](https://github.com/ggml-org/whisper.cpp), Vulkan build) on the `PATH`, plus a ggml model.
- `GEMINI_API_KEY` and `TYPESAFE_API_KEY` for subtitle filtering.

On macOS, ffmpeg uses VideoToolbox, the GPU index is ignored and whisper runs without a device flag. This is for development and testing only.

## Build

```sh
$ go build
$ go test ./...
```

## Usage

Every command works on a goamt database. Supported media extensions are `.mp4`, `.mkv` and `.avi`.

### create

```sh
$ goamt create --database goamt.db
```

### update

Scans a library and adds new files to the database. Renamed files (same hash, new path) are updated in place and keep their transcoded state. Run it after adding or renaming media, e.g. with [yamr](https://github.com/jamesl33/yamr).

```sh
$ goamt update --database goamt.db --path .
```

```sh
$ sqlite3 goamt.db 'select * from library;'
id  path                   discovered  transcoded  hash
--  ---------------------  ----------  ----------  ----------
1   movie.mkv              1613768770              1733426259
2   tv show - S01E01.mp4   1613768770              1283239824
```

### transcode

Transcodes every entry that has no `transcoded` timestamp, then records the timestamp so the file is skipped from then on. The entry stays so that renames are still detected.

```sh
$ goamt transcode --database goamt.db --path .
```

| Flag | Default | Description |
|------|---------|-------------|
| `--entries`, `-e` | vCPU count | Entries transcoded concurrently |
| `--threads`, `-t` | `2` | Number of AMD GPUs; GPU `n` uses `/dev/dri/renderD(128+n)` |
| `--whisper-model` | `~/.local/share/whisper/ggml-large-v3.bin` | whisper.cpp ggml model |
| `--gemini-model` | `gemini-2.5-flash` (or `GOAMT_GEMINI_MODEL`) | Gemini model for subtitle filtering |

Only one transcode runs per GPU at a time, since concurrent jobs on one GPU share compute.

Each file is transcoded in two ffmpeg passes:

1. Measure loudness with `loudnorm`.
2. Encode H.264 (`high`, level 5.1, QP 20 on VAAPI, quality 70 on VideoToolbox) and stereo AAC (192k, 48kHz) with the measured `loudnorm` values, dropping chapters, metadata and subtitles. The output is written as `<name>.transcoding.mp4`, then renamed to `<name>.mp4`.

### Subtitles

Transcoding strips subtitles, so goamt writes `<name>.en.srt` for each file:

1. Extract the embedded English subtitles from the source.
2. Translate the transcoded audio to English with whisper.cpp, in overlapping 60s chunks (10s overlap) with language detected per chunk.
3. Merge: embedded cues always win; whisper cues are only added where no embedded cue overlaps. Cues shorter than the minimum are extended up to the next cue.
4. Gemini flags cues that are not part of the story, each sent with its start time and duration:
   - Rip/sync credits, adverts and release title cards.
   - Whisper hallucinations such as "Thanks for watching" or bare music notes.
5. Each flagged cue is confirmed by Jev (using the surrounding cues) and is only dropped when Jev is clearly sure it is not story. When unsure, the cue is kept.

### convert

Converts a [pytranscoder](https://github.com/jamesl33/pytranscoder) yaml store into a goamt database.

```sh
$ goamt convert --source store.yaml --database goamt.db
```

### version

Prints version information.

## Configuration

| Variable | Description |
|----------|-------------|
| `GOAMT_LOG_LEVEL` | `debug` (default), `info`, `warn`, `error` or `fatal` |
| `GOAMT_DISPLAY_STACKTRACE` | Show stack traces on errors |
| `GOAMT_GEMINI_MODEL` | Default for `--gemini-model` |
| `GEMINI_API_KEY` | Gemini API key |
| `TYPESAFE_API_KEY` | TypeSafe Jev API key |

goamt logs at debug by default because it is meant to be scripted; the full log allows retrospective debugging.

## Design

- **Renames:** entries store a hash alongside the path, so renamed files are recognised. The hash is a fast non-cryptographic seeking hash. A full update of a cold 2TB library on spinning disks takes about 5 minutes at 1% CPU, and about 40 seconds when cached.
- **Recovery:** transcodes are tracked as jobs in SQLite and applied in ordered stages, so an interrupted transcode (e.g. a power cut) is rolled back or completed on the next run.
- **Concurrency:** a worker pool bounded by `--entries`, with one job per GPU.

## License

Copyright 2020 James Lee <jamesl33info@gmail.com>

Licensed under the Apache License, Version 2.0 (the "License"); you may not use this file except in compliance with the License. You may obtain a copy of the License at

   http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software distributed under the License is distributed on an "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied. See the License for the specific language governing permissions and limitations under the License.
