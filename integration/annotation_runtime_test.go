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

package integration_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/longxi-go/gosr/tools/pkg/annotation/generate"
	"github.com/longxi-go/nemo/pkg/codegen"
)

func TestBindingConsumesIndependentlyGeneratedSchemaOwners(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), consumerModule(t, "consumer"))
	if err := os.Mkdir(filepath.Join(dir, "schema"), 0o755); err != nil {
		t.Fatal(err)
	}
	for target, source := range map[string]string{
		"schema/defs.go": "schema.go.tmpl",
		"config.go":      "config.go.tmpl",
		"config_test.go": "config_test.go.tmpl",
	} {
		write(t, filepath.Join(dir, target), read(t, filepath.Join("testdata/annotation-runtime", source)))
	}
	command(t, dir, "go", "mod", "tidy")
	if _, err := generate.Run(context.Background(), generate.Options{
		Dir:   dir,
		Roots: []string{"./schema"},
	}); err != nil {
		t.Fatal(err)
	}
	owner := filepath.Join(dir, "schema", generate.FileName)
	before := read(t, owner)
	options := codegen.Options{
		Dir: dir,
	}
	if _, err := codegen.Run(context.Background(), options); err != nil {
		t.Fatal(err)
	}
	options.Check = true
	if _, err := codegen.Run(context.Background(), options); err != nil {
		t.Fatal(err)
	}
	if read(t, owner) != before {
		t.Fatal("binding generator changed schema owner output")
	}
	command(t, dir, "go", "test", "./...")
}
