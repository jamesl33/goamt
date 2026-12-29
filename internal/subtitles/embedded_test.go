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

import "testing"

func TestIsEnglishText(t *testing.T) {
	type test struct {
		language, codec string
		expected        bool
	}

	tests := []*test{
		{"eng", "subrip", true},
		{"", "subrip", true},
		{"eng", "ass", true},
		{"fre", "subrip", false},
		{"und", "subrip", false},
		{"eng", "hdmv_pgs_subtitle", false},
	}

	for _, test := range tests {
		actual := isEnglishText(test.language, test.codec)
		if actual != test.expected {
			t.Fatalf("Expected %v for %q/%q but got %v", test.expected, test.language, test.codec, actual)
		}
	}
}
