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

// Package gemini - Judges subtitle cues using the Gemini API.
package gemini

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"google.golang.org/genai"
)

// prompt instructs the model what counts as junk. Dropping real dialogue is worse than keeping an advert.
const prompt = `You clean the subtitle cues of a TV episode or film. Each input line is "index [HH:MM:SS.mmm +duration] text", the start time and how long the cue is shown.
Return the indexes of every cue that is NOT part of the story:
1. Release/rip credits: encoded, ripped, synced or subtitled by someone, release group names (PSA, YIFY, ...), subtitle site names, URLs, adverts, donation or "rate this subtitle" requests.
2. Title cards added by the release: the show or film name, season/episode numbers (e.g. "1x06", "S01E06"), the episode title, the original air date, music note symbols around a title.
3. Speech recognition hallucinations: filler a speech model invents over silence or music, such as "Thank you for watching", "Thanks for watching", "We'll be right back", "Please subscribe", or a cue made only of music note symbols (e.g. "♪♪♪") with no lyrics, especially when it repeats back to back or is shown for a very long or exactly round duration (10 or 30 seconds, e.g. +29.970s) for so few words.
Most files contain few such cues, usually at the very start or end, so a short or empty list is the normal answer. Keep everything else: dialogue, songs, narration, on-screen text belonging to the story, lines in invented languages (Dothraki, Valyrian), and sound descriptions such as "(dramatic music)" (but not bare music note symbols without words).
Examples of cues to return:
[00:01:45.553 +4.000s] ReEncoded By Dr.XJ | PSA www.PSArips.com
[00:01:41.529 +3.500s] ♪ Game of Thrones 1x06 ♪ A Golden Crow Original Air Date on May 22, 2011
Examples of cues to keep:
[00:00:30.000 +2.100s] (upbeat music)
[00:02:25.659 +1.800s] Your pardon, Your Grace.
[00:16:56.031 +2.500s] <i>Khalakka Dothrae!</i>
[00:07:12.348 +3.000s] (distant horn blows)
When genuinely unsure, keep the cue.`

// Gemini is a client for judging cues against the Gemini API.
type Gemini struct {
	client *genai.Client
	model  string
}

// New creates a client for the given model. The API key is read from 'GEMINI_API_KEY' by the genai client.
func New(ctx context.Context, model string) (*Gemini, error) {
	client, err := genai.NewClient(ctx, &genai.ClientConfig{Backend: genai.BackendGeminiAPI})
	if err != nil {
		return nil, fmt.Errorf("failed to create client: %w", err)
	}

	return &Gemini{client: client, model: model}, nil
}

// Junk returns the indexes (into cues) of the cues which don't belong to the media.
func (g *Gemini) Junk(ctx context.Context, cues []string) ([]int, error) {
	var lines strings.Builder

	for i, cue := range cues {
		fmt.Fprintf(&lines, "%d %s\n", i, cue)
	}

	temperature := float32(0)

	config := genai.GenerateContentConfig{
		SystemInstruction: genai.NewContentFromText(prompt, genai.RoleUser),
		Temperature:       &temperature,
		ResponseMIMEType:  "application/json",
		ResponseSchema: &genai.Schema{
			Type:     genai.TypeObject,
			Required: []string{"junk"},
			Properties: map[string]*genai.Schema{
				"junk": {Type: genai.TypeArray, Items: &genai.Schema{Type: genai.TypeInteger}},
			},
		},
	}

	resp, err := g.client.Models.GenerateContent(ctx, g.model, genai.Text(lines.String()), &config)
	if err != nil {
		return nil, fmt.Errorf("failed to query gemini: %w", err)
	}

	content := resp.Text()

	var result struct {
		Junk []int `json:"junk"`
	}

	err = json.Unmarshal([]byte(content), &result)
	if err != nil {
		return nil, fmt.Errorf("failed to parse model output %q: %w", content, err)
	}

	return result.Junk, nil
}
