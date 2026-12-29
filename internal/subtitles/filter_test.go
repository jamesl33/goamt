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
	"context"
	"errors"
	"strings"
	"testing"
)

type fakeJudge struct {
	err error
}

func (f fakeJudge) Junk(_ context.Context, cues []string) ([]int, error) {
	var junk []int

	for i, cue := range cues {
		if strings.Contains(cue, "junk") {
			junk = append(junk, i)
		}
	}

	return junk, f.err
}

func TestDropJunk(t *testing.T) {
	subtitles := subs(item(0, 2, "keep"), item(2, 4, "junk"), item(4, 6, "keep"))

	err := dropJunk(context.Background(), fakeJudge{}, subtitles)
	if err != nil {
		t.Fatal(err)
	}

	if len(subtitles.Items) != 2 {
		t.Fatalf("Expected 2 cues but got %d", len(subtitles.Items))
	}
}

func TestDropJunkBatches(t *testing.T) {
	subtitles := subs()
	for i := 0; i < filterBatch+10; i++ {
		text := "keep"
		if i == filterBatch+5 {
			text = "junk"
		}

		subtitles.Items = append(subtitles.Items, item(i, i+1, text))
	}

	err := dropJunk(context.Background(), fakeJudge{}, subtitles)
	if err != nil {
		t.Fatal(err)
	}

	if len(subtitles.Items) != filterBatch+9 {
		t.Fatalf("Expected %d cues but got %d", filterBatch+9, len(subtitles.Items))
	}
}

func TestDropJunkError(t *testing.T) {
	err := dropJunk(context.Background(), fakeJudge{err: errors.New("boom")}, subs(item(0, 2, "keep")))
	if err == nil {
		t.Fatal("Expected an error")
	}
}

type fakeJudgeIndexes []int

func (f fakeJudgeIndexes) Junk(context.Context, []string) ([]int, error) { return f, nil }

type fakeConfirmer struct{ calls int }

func (f *fakeConfirmer) Junk(_ context.Context, cues []string, index int) (bool, error) {
	f.calls++
	return index != 0, nil
}

func TestConfirmedJunk(t *testing.T) {
	confirmer := &fakeConfirmer{}
	confirmed := Confirmed{Judge: fakeJudgeIndexes{0, 1, 1, 7, -1}, Confirmer: confirmer}

	junk, err := confirmed.Junk(context.Background(), []string{"a", "b", "c"})
	if err != nil {
		t.Fatal(err)
	}

	if len(junk) != 1 || junk[0] != 1 {
		t.Fatalf("Expected [1] but got %v", junk)
	}

	// Index 0 and 1 only, duplicates and out of range skipped
	if confirmer.calls != 2 {
		t.Fatalf("Expected 2 confirmer calls but got %d", confirmer.calls)
	}
}

type recordingJudge struct{ cues []string }

func (r *recordingJudge) Junk(_ context.Context, cues []string) ([]int, error) {
	r.cues = cues
	return nil, nil
}

func TestDropJunkCueFormat(t *testing.T) {
	judge := &recordingJudge{}

	err := dropJunk(context.Background(), judge, subs(item(30, 60, "We'll be right back.")))
	if err != nil {
		t.Fatal(err)
	}

	expected := []string{"[00:00:30.000 +30.000s] We'll be right back."}
	if len(judge.cues) != 1 || judge.cues[0] != expected[0] {
		t.Fatalf("Expected %v but got %v", expected, judge.cues)
	}
}
