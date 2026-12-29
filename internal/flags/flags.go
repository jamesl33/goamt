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

// Package flags provides custom command line flag types.
package flags

import (
	"fmt"
	"strconv"

	"github.com/spf13/pflag"
)

// positiveInt - A flag value which rejects anything less than one; a non-positive thread/entry count would panic or
// leave the worker pool without any workers.
type positiveInt struct {
	value *int
}

// String - Implements 'pflag.Value'.
func (p positiveInt) String() string {
	if p.value == nil {
		return "0"
	}

	return strconv.Itoa(*p.value)
}

// Set - Implements 'pflag.Value'.
func (p positiveInt) Set(s string) error {
	value, err := strconv.Atoi(s)
	if err != nil {
		return fmt.Errorf("failed to parse '%s' as an integer: %w", s, err)
	}

	if value < 1 {
		return fmt.Errorf("must be at least 1 but got %d", value)
	}

	*p.value = value

	return nil
}

// Type - Implements 'pflag.Value'.
func (p positiveInt) Type() string {
	return "int"
}

// PositiveIntVarP - Like 'pflag.FlagSet.IntVarP', but the flag must be at least one.
func PositiveIntVarP(flags *pflag.FlagSet, p *int, name, shorthand string, value int, usage string) {
	*p = value
	flags.VarP(positiveInt{value: p}, name, shorthand, usage)
}
