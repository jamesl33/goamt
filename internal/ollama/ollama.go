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

// Package ollama - Judges subtitle cues using a local Ollama instance.
package ollama

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/apex/log"
	"github.com/ollama/ollama/api"
)

// prompt instructs the model what counts as junk. Dropping real dialogue is worse than keeping an advert.
const prompt = `You clean subtitle cues from a TV episode or film. Each input line is "index [HH:MM:SS.mmm] text".
Return the indexes of every cue that is NOT part of the story:
1. Release/rip credits: encoded, ripped, synced or subtitled by someone, release group names (PSA, YIFY, ...), subtitle site names, URLs, adverts, donation or "rate this subtitle" requests.
2. Title cards added by the release: the show or film name, season/episode numbers (e.g. "1x06", "S01E06"), the episode title, the original air date, music note symbols around a title.
Most batches contain no such cues, so an empty list is the normal answer. Keep everything else: dialogue, songs, narration, on-screen text belonging to the story, lines in invented languages (Dothraki, Valyrian), and sound descriptions such as "(dramatic music)".
Examples of cues to return:
[00:01:45.553] ReEncoded By Dr.XJ | PSA www.PSArips.com
[00:01:41.529] ♪ Game of Thrones 1x06 ♪ A Golden Crow Original Air Date on May 22, 2011
Examples of cues to keep:
[00:00:30.000] (upbeat music)
[00:02:25.659] Your pardon, Your Grace.
[00:16:56.031] <i>Khalakka Dothrae!</i>
[00:07:12.348] (distant horn blows)
When genuinely unsure, keep the cue.`

// schema constrains the model's reply to {"junk": [<index>, ...]}.
const schema = `{"type":"object","required":["junk"],"properties":{"junk":{"type":"array","items":{"type":"integer"}}}}`

// Ollama is a client for judging cues against a local Ollama instance.
type Ollama struct {
	client *api.Client
	model  string
}

// New creates a client for the given model. The instance is located via Ollama's own OLLAMA_HOST environment
// variable (see api.ClientFromEnvironment).
func New(model string) (*Ollama, error) {
	client, err := api.ClientFromEnvironment()
	if err != nil {
		return nil, fmt.Errorf("failed to create client: %w", err)
	}

	return &Ollama{client: client, model: model}, nil
}

// confirmPrompt asks about a single flagged cue, a narrower question than the batch scan so false positives are caught.
const confirmPrompt = `You review one subtitle cue from a TV episode or film. Answer "junk" only if it is clearly not part of the story: a release/rip/subtitle-author credit, release group name, URL, advert, or a title card added by the release (show name, season/episode number, episode title, original air date).
Answer "story" for everything else: spoken dialogue, shouting, chanting, songs, narration, lines in invented languages (Dothraki, Valyrian), on-screen text from the story and sound descriptions.
When unsure, answer "story".`

// confirmSchema constrains the confirmation reply to {"verdict": "junk"|"story"}.
const confirmSchema = `{"type":"object","required":["verdict"],"properties":{"verdict":{"type":"string","enum":["junk","story"]}}}`

// Junk returns the indexes (into cues) of the cues which don't belong to the media. The model first scans the cues,
// then each cue it flagged is confirmed on its own.
func (o *Ollama) Junk(ctx context.Context, cues []string) ([]int, error) {
	var lines strings.Builder

	for i, cue := range cues {
		fmt.Fprintf(&lines, "%d %s\n", i, cue)
	}

	content, err := o.ask(ctx, prompt, lines.String(), schema)
	if err != nil {
		return nil, err
	}

	var result struct {
		Junk []int `json:"junk"`
	}

	err = json.Unmarshal([]byte(content), &result)
	if err != nil {
		return nil, fmt.Errorf("failed to parse model output %q: %w", content, err)
	}

	var (
		junk []int
		seen = make(map[int]bool, len(result.Junk))
	)

	for _, index := range result.Junk {
		if index < 0 || index >= len(cues) || seen[index] {
			continue
		}

		seen[index] = true

		confirmed, err := o.confirm(ctx, cues[index])
		if err != nil {
			return nil, err
		}

		if !confirmed {
			log.WithFields(log.Fields{"cue": cues[index]}).Debug("Ignoring flag, not confirmed")
			continue
		}

		junk = append(junk, index)
	}

	return junk, nil
}

// confirm asks the model whether a single cue is junk.
func (o *Ollama) confirm(ctx context.Context, cue string) (bool, error) {
	content, err := o.ask(ctx, confirmPrompt, cue, confirmSchema)
	if err != nil {
		return false, err
	}

	var result struct {
		Verdict string `json:"verdict"`
	}

	err = json.Unmarshal([]byte(content), &result)
	if err != nil {
		return false, fmt.Errorf("failed to parse model output %q: %w", content, err)
	}

	return result.Verdict == "junk", nil
}

// ask sends a single system/user exchange constrained to the given JSON schema, returning the model's reply.
func (o *Ollama) ask(ctx context.Context, system, user, format string) (string, error) {
	var (
		content strings.Builder
		stream  = false
	)

	err := o.client.Chat(ctx, &api.ChatRequest{
		Model: o.model,
		Messages: []api.Message{
			{Role: "system", Content: system},
			{Role: "user", Content: user},
		},
		Stream:  &stream,
		Format:  json.RawMessage(format),
		Options: map[string]interface{}{"temperature": 0},
	}, func(response api.ChatResponse) error {
		content.WriteString(response.Message.Content)
		return nil
	})
	if err != nil {
		return "", fmt.Errorf("failed to query ollama: %w", err)
	}

	return content.String(), nil
}
