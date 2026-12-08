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
	"go/ast"
	"go/token"

	core "github.com/longxi-go/gosr/pkg/annotation"
	"github.com/longxi-go/gosr/tools/pkg/annotation"
)

// Only declaration documentation receives a target. Package, trailing and
// orphan comments deliberately retain an invalid target, so metadata cannot
// silently move to a neighboring declaration or impersonate a struct field.
func annotationTargets(file *ast.File) map[*ast.CommentGroup]core.Target {
	targets := make(map[*ast.CommentGroup]core.Target)
	ast.Inspect(file, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.GenDecl:
			if node.Tok != token.TYPE {
				break
			}
			for _, spec := range node.Specs {
				typed := spec.(*ast.TypeSpec)
				var target core.Target
				switch typed.Type.(type) {
				case *ast.StructType:
					target = core.StructTarget
				case *ast.InterfaceType:
					target = core.InterfaceTarget
				}
				comments := annotation.TypeComments(node, typed)
				// A shared declaration comment cannot select two incompatible targets.
				if previous, exists := targets[comments]; exists && previous != target {
					target = ""
				}
				targets[comments] = target
			}
		case *ast.FuncDecl:
			target := core.FunctionTarget
			if node.Recv != nil {
				target = core.MethodTarget
			}
			targets[node.Doc] = target
		case *ast.StructType:
			for _, field := range node.Fields.List {
				targets[field.Doc] = core.FieldTarget
			}
		case *ast.InterfaceType:
			// Embedded interfaces are not method declarations.
			for _, field := range node.Methods.List {
				if _, method := field.Type.(*ast.FuncType); method {
					targets[field.Doc] = core.MethodTarget
				}
			}
		}
		return true
	})
	return targets
}
