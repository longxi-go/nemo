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

	core "github.com/longxi-go/gosr/pkg/annotation"
	"github.com/longxi-go/nemo/pkg/codegen"
)

func TestBuiltinBindingsAndConfigurationReferenceForms(t *testing.T) {
	for _, test := range []struct {
		name       string
		properties string
		importLine string
	}{
		{
			name:       "short",
			properties: "+at:props:ConfigurationProperties",
		},
		{
			name:       "custom alias",
			properties: "+at:props:settings.ConfigurationProperties",
			importLine: "// +annotation:import:alias=settings,path=\"github.com/longxi-go/gosr/pkg/annotation/props\"\n",
		},
		{
			name:       "full path",
			properties: "+at:props:github.com/longxi-go/gosr/pkg/annotation/props.ConfigurationProperties",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, filepath.Join(dir, "go.mod"), consumerModule(t, "consumer"))
			if err := os.Mkdir(filepath.Join(dir, "schema"), 0o755); err != nil {
				t.Fatal(err)
			}
			write(t, filepath.Join(dir, "schema/defs.go"), read(t, "testdata/source-annotations/defs.go.tmpl"))
			source := read(t, "testdata/source-annotations/custom.go.tmpl")
			source = strings.Replace(source, "// +annotation:import:alias=audit,path=\"consumer/schema\"\n", test.importLine, 1)
			source = strings.Replace(source, "+at:custom:audit.Audited", "+at:framework:Audited", 1)
			source = strings.Replace(source, "+at:props:ConfigurationProperties", test.properties, 1)
			write(t, filepath.Join(dir, "config.go"), source)
			command(t, dir, "go", "mod", "tidy")
			options := codegen.Options{
				Dir: dir,
				Builtins: []core.Builtin{
					{
						Namespace: "framework",
						Definition: core.Identity{
							PackagePath: "consumer/schema",
							Name:        "Audited",
						},
					},
				},
			}
			if _, err := codegen.Run(context.Background(), options); err != nil {
				t.Fatal(err)
			}
			imports := read(t, filepath.Join(dir, "zz_annotations.import.gen.go"))
			if !strings.Contains(imports, `"consumer/schema"`) || !strings.Contains(imports, `"github.com/longxi-go/gosr/pkg/annotation/props"`) {
				t.Fatalf("canonical schema imports missing: %s", imports)
			}
			options.Check = true
			if _, err := codegen.Run(context.Background(), options); err != nil {
				t.Fatal(err)
			}
			if _, err := codegen.Inspect(context.Background(), options); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestStandardHTTPAnnotationsNeedNoAdditionalCatalog(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), consumerModule(t, "consumer"))
	write(t, filepath.Join(dir, "config.go"), read(t, "testdata/source-annotations/http.go.tmpl"))
	command(t, dir, "go", "mod", "tidy")
	options := codegen.Options{
		Dir: dir,
	}
	if _, err := codegen.Run(context.Background(), options); err != nil {
		t.Fatal(err)
	}
	imports := read(t, filepath.Join(dir, "zz_annotations.import.gen.go"))
	if !strings.Contains(imports, `"github.com/longxi-go/gosr/pkg/annotation/http"`) || strings.Contains(imports, "github.com/longxi-go/ioc") {
		t.Fatalf("HTTP declarations acquired an IoC dependency or were not retained: %s", imports)
	}
	generated := read(t, filepath.Join(dir, "zz_nemo.gen.go"))
	if strings.Contains(generated, "func (v *Orders)") || strings.Contains(generated, "gin") {
		t.Fatal("configuration generator created HTTP runtime behavior")
	}
	options.Check = true
	if _, err := codegen.Run(context.Background(), options); err != nil {
		t.Fatal(err)
	}
	report, err := codegen.Inspect(context.Background(), options)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, file := range report.Files {
		for _, name := range file.Types {
			if name != "Config" {
				t.Fatalf("HTTP controller treated as bindable configuration: %s", name)
			}
			found = true
		}
	}
	if !found {
		t.Fatal("configuration output was not reported")
	}
	dependencies := command(t, dir, "go", "list", "-deps", ".")
	if strings.Contains(dependencies, "github.com/longxi-go/ioc") || strings.Contains(dependencies, "gosr/pkg/annotation/http") {
		t.Fatal("comment-only HTTP metadata leaked into runtime dependencies")
	}
}
