// Copyright © 2026-present the longxi-go/nemo authors. All rights reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package source

import (
	"errors"
	"strconv"
	"strings"
	"testing"

	gosr "github.com/longxi-go/gosr/pkg/environment"
	"github.com/longxi-go/nemo/pkg/maptypes"
)

func TestOSUnnamedEntries(t *testing.T) {
	for _, entry := range []string{
		`=C:=C:\work`,
		`=D:=D:\development`,
		"=SYNTHETIC_STATE=opaque",
		"==opaque",
		"=opaque",
		"=",
		"NO_ASSIGNMENT",
		"",
	} {
		t.Run(strconv.Quote(entry), func(t *testing.T) {
			p := osProvider{
				name: "process",
			}
			values, err := p.properties([]string{entry, "APP_PORT=8080", "EMPTY=", "TOKEN=a=b=c"})
			if err != nil {
				t.Fatal("unnamed entry rejected the process snapshot", err)
			}
			wantValues := maptypes.StringMap[string]{
				"app.port": "8080",
				"empty":    "",
				"token":    "a=b=c",
			}
			for key, want := range wantValues {
				property, found := values[key]
				if !found || !property.Value.Equal(gosr.String(want)) || property.Origin.Key != key {
					t.Fatalf("ordinary environment property %q changed", key)
				}
			}
			if len(values) != 3 {
				t.Fatal("unnamed entry was published as a property")
			}
		})
	}
}

func TestOSNameDiagnostics(t *testing.T) {
	for _, tt := range []struct {
		name       string
		prefix     string
		entries    []string
		rejected   string
		invalidKey bool
	}{
		{
			name:       "whitespace",
			entries:    []string{" BAD\t=private-value"},
			rejected:   " BAD\t",
			invalidKey: true,
		},
		{
			name:       "prefix only",
			prefix:     "APP_",
			entries:    []string{"APP_=private-value"},
			rejected:   "APP_",
			invalidKey: true,
		},
		{
			name:     "alias",
			entries:  []string{"APP_PORT=original", "app.port=private-value"},
			rejected: "app.port",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			p := osProvider{
				name:   "process",
				prefix: tt.prefix,
			}
			_, err := p.properties(tt.entries)
			if !errors.Is(err, &gosr.Error{
				Code: gosr.SourceFailed,
			}) {
				t.Fatalf("expected source failure, got %v", err)
			}
			if tt.invalidKey && !errors.Is(err, &gosr.Error{
				Code: gosr.InvalidKey,
			}) {
				t.Fatal("key validation cause was lost", err)
			}
			if !strings.Contains(err.Error(), strconv.Quote(tt.rejected)) ||
				strings.Contains(err.Error(), "private-value") || strings.ContainsAny(err.Error(), "\t\n") {
				t.Fatalf("missing or unsafe environment name diagnostic: %v", err)
			}
		})
	}
}
