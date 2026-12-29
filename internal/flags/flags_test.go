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

package flags

import (
	"testing"

	"github.com/spf13/pflag"
)

func TestPositiveIntVarP(t *testing.T) {
	var (
		value int
		flags = pflag.NewFlagSet("test", pflag.ContinueOnError)
	)

	PositiveIntVarP(flags, &value, "threads", "t", 4, "usage")

	if value != 4 {
		t.Fatalf("Expected the default to be set but got %d", value)
	}

	for _, arg := range []string{"0", "-1", "abc"} {
		if flags.Parse([]string{"--threads", arg}) == nil {
			t.Fatalf("Expected '%s' to be rejected", arg)
		}
	}

	err := flags.Parse([]string{"--threads", "2"})
	if err != nil || value != 2 {
		t.Fatalf("Expected '2' to be accepted but got %d (%v)", value, err)
	}
}
