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
	"os"
	"path/filepath"
	"testing"

	"github.com/asticode/go-astisub"
)

func TestSRTRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.srt")
	items := []*astisub.Item{item(1, 2, "one"), item(3, 4, "two")}

	err := writeSRT(path, subs(items...))
	if err != nil {
		t.Fatalf("Expected to write SRT: %v", err)
	}

	parsed, err := readSRT(path)
	if err != nil {
		t.Fatalf("Expected to read SRT: %v", err)
	}

	for i, item := range parsed.Items {
		if item.StartAt != items[i].StartAt || item.EndAt != items[i].EndAt || item.String() != items[i].String() {
			t.Fatalf("Expected %v but got %v", items[i], item)
		}
	}

	if len(parsed.Items) != len(items) {
		t.Fatalf("Expected %d items but got %d", len(items), len(parsed.Items))
	}
}

func TestWriteSRTEmpty(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.srt")

	err := writeSRT(path, subs())
	if err != nil {
		t.Fatalf("Expected no error for no cues: %v", err)
	}

	_, err = os.Stat(path)
	if !os.IsNotExist(err) {
		t.Fatalf("Expected no file to be written: %v", err)
	}
}
