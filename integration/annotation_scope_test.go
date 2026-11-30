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
	"strings"
	"testing"

	"github.com/longxi-go/nemo/pkg/codegen"
)

func TestSourceAnnotationScopesKeepPackageInputsIndependent(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), consumerModule(t, "consumer"))
	for name, fixture := range map[string]string{
		"schema/defs.go":   "source-annotations/defs.go.tmpl",
		"first/config.go":  "annotation-scopes/first.go.tmpl",
		"second/config.go": "annotation-scopes/second.go.tmpl",
	} {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		write(t, path, read(t, filepath.Join("testdata", fixture)))
	}
	command(t, dir, "go", "mod", "tidy")
	options := codegen.Options{
		Dir:   dir,
		Roots: []string{"./..."},
	}
	if _, err := codegen.Run(context.Background(), options); err != nil {
		t.Fatal(err)
	}
	first := read(t, filepath.Join(dir, "first/zz_annotations.import.gen.go"))
	secondPath := filepath.Join(dir, "second/zz_annotations.import.gen.go")
	second := read(t, secondPath)
	if !strings.Contains(first, `"consumer/schema"`) || strings.Contains(second, `"consumer/schema"`) {
		t.Fatalf("package input inventories overlap:\nfirst:\n%s\nsecond:\n%s", first, second)
	}
	schema := filepath.Join(dir, "schema/defs.go")
	write(t, schema, strings.ReplaceAll(read(t, schema), "default=stable", "default=changed"))
	options.Check = true
	options.Roots = []string{"./second"}
	if _, err := codegen.Run(context.Background(), options); err != nil {
		t.Fatalf("unrelated schema invalidated second package: %v", err)
	}
	options.Roots = []string{"./first"}
	if _, err := codegen.Run(context.Background(), options); err == nil {
		t.Fatal("consulted schema change was not detected")
	}
	if read(t, secondPath) != second {
		t.Fatal("read-only check changed second package inputs")
	}
}
