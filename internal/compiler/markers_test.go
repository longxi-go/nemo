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

package compiler

import (
	"go/parser"
	"go/token"
	"testing"

	core "github.com/longxi-go/gosr/pkg/annotation"
)

func TestAnnotationTargetsPreserveSemanticSites(t *testing.T) {
	source := `// package
package fixture
// struct
type Config struct {
 // field
 Value int
}
// interface
type Listener interface {
 // interface method
 Listen()
}
// function
func Configure() {}
// method
func (*Config) Bind() {}
type Other struct{} // trailing
`
	file, err := parser.ParseFile(token.NewFileSet(), "config.go", source, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	targets := annotationTargets(file)
	want := []core.Target{"", core.StructTarget, core.FieldTarget, core.InterfaceTarget, core.MethodTarget, core.FunctionTarget, core.MethodTarget, ""}
	if len(file.Comments) != len(want) {
		t.Fatalf("comments = %d", len(file.Comments))
	}
	for i, group := range file.Comments {
		if got := targets[group]; got != want[i] {
			t.Fatalf("%s target = %s, want %s", group.Text(), got, want[i])
		}
	}
}
