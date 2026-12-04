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

//go:build windows

package source_test

import (
	"context"
	"os"
	"slices"
	"testing"

	gosr "github.com/longxi-go/gosr/pkg/environment"
	"github.com/longxi-go/nemo/pkg/source"
)

func TestWindowsDriveEnvironment(t *testing.T) {
	t.Setenv("=D:", `D:\work`)
	t.Setenv("NEMO_WINDOWS_VALUE", "a=b")
	if !slices.Contains(os.Environ(), `=D:=D:\work`) {
		t.Fatal("Windows drive entry was not present in the process environment")
	}
	provider, err := source.NewOS("windows", "")
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := provider.Fetch(context.Background())
	if err != nil {
		t.Fatal("Windows drive entry rejected the process snapshot", err)
	}
	property, found, err := snapshot.Lookup("nemo.windows.value")
	if err != nil || !found || !property.Value.Equal(gosr.String("a=b")) {
		t.Fatal("ordinary Windows environment value changed", found, err)
	}
	if slices.Contains(snapshot.Keys(), "") {
		t.Fatal("Windows pseudo-variable became a property")
	}
}
