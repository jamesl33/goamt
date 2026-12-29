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

// Package jev - Confirms flagged subtitle cues using TypeSafe Jev.
package jev

import (
	"context"
	"fmt"

	"github.com/apex/log"
	"github.com/mattn/go-jev"
)

const (
	// story is the category of cues which belong to the media.
	story = "story"

	// storyMargin is the probability of 'story' below which a flagged cue is confirmed as junk, so a cue is only dropped
	// when Jev is clearly sure it is not part of the story.
	storyMargin = 0.3

	// contextCues is the number of cues either side of the flagged cue shown to Jev.
	contextCues = 5
)

// instructions describe the categories to Jev.
const instructions = `Subtitle cue "cue" comes from a TV episode or film, "before" and "after" are the cues around it, each as "[start +duration] text". Which category is the cue? Dialogue, songs, narration, lines in invented languages, on-screen text from the story and sound descriptions such as "(dramatic music)" are story. Filler a speech model invents over silence or music, such as "Thank you for watching" or "We'll be right back", or a cue of only music note symbols without lyrics, is a hallucination.`

// Jev is a client for confirming flagged cues with the TypeSafe API.
type Jev struct {
	client *jev.Client
}

// New creates a client which calls the TypeSafe API with the given key.
func New(key string) *Jev {
	return &Jev{client: jev.NewClient(jev.WithAPIKey(key))}
}

// state is what Jev judges.
type state struct {
	// Cue is the flagged cue.
	Cue string `json:"cue"`

	// Before are the cues before the flagged cue.
	Before []string `json:"before"`

	// After are the cues after the flagged cue.
	After []string `json:"after"`
}

// Junk returns whether the cue at the index of cues is junk: not part of the story.
func (j *Jev) Junk(ctx context.Context, cues []string, index int) (bool, error) {
	s := state{
		Cue:    cues[index],
		Before: cues[max(0, index-contextCues):index],
		After:  cues[index+1 : min(len(cues), index+1+contextCues)],
	}

	question := jev.Question{
		Type:         "choice",
		Instructions: instructions,
		Criteria: jev.Options{
			{Name: story, Desc: "spoken dialogue, songs, narration, on-screen text or sound descriptions belonging to the story"},
			{Name: "credit", Desc: "release, rip, sync or subtitle author credit, release group name, subtitle site name or URL"},
			{Name: "advert", Desc: "advert, donation request or request to rate the subtitles"},
			{Name: "hallucination", Desc: "filler invented by speech recognition over silence or music, such as \"Thank you for watching\", \"We'll be right back\" or bare music note symbols without lyrics"},
			{Name: "title_card", Desc: "show or film name, season/episode number, episode title or original air date added by the release"},
		},
	}

	answer, err := j.client.Ask(ctx, s, question)
	if err != nil {
		return false, fmt.Errorf("failed to ask jev: %w", err)
	}

	probability, ok := answer.Probabilities[story]
	if !ok {
		return false, fmt.Errorf("missing probability: %s", story)
	}

	fields := log.Fields{"cue": s.Cue, "category": answer.Choice, "story": probability}
	log.WithFields(fields).Debug("Confirmed flagged cue")

	return probability < storyMargin, nil
}
