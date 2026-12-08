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
	"bytes"
	"context"
	"errors"
	"fmt"
	"path/filepath"

	fileoutput "github.com/longxi-go/gosr/pkg/codegen/output"
	"github.com/longxi-go/gosr/tools/pkg/annotation"
)

const (
	generatedOutputIsStaleFormat                   = "generated output is stale: %s"
	outputRequiresValidatedGeneratedOverlayMessage = "output requires validated generated overlay"
)

func finishGeneration(ctx context.Context, g *generation) error {
	// 1. Report only outputs whose final overlay has passed validation.
	if !g.validated {
		return errors.New(outputRequiresValidatedGeneratedOverlayMessage)
	}
	for _, out := range g.outputs {
		g.report.Files = append(g.report.Files, out.file)
	}
	// Inspection describes prospective files without requiring fresh disk bytes.
	if g.inspect {
		return nil
	}
	// 2. Recheck destination ownership before comparison or any publication.
	for _, out := range g.outputs {
		old, _, err := readGeneratedOutput(out.file.Path)
		if err != nil {
			return err
		}
		if bytes.Equal(old, out.Content) {
			continue
		}
		if g.options.Check {
			return fmt.Errorf(generatedOutputIsStaleFormat, out.file.Path)
		}
	}
	if g.options.Check {
		return nil
	}
	// 3. Delegate set preflight, staging and per-file replacement to the shared
	// committer. A late filesystem failure may still leave earlier files replaced.
	set, err := outputArtifacts(g.outputs)
	if err != nil {
		return err
	}
	return fileoutput.Commit(ctx, set, fileoutput.Options{
		Owns: ownsGeneratedOutput,
	})
}

func ownsGeneratedOutput(path string, current []byte) bool {
	// The shared retention artifact keeps its Gosr owner even in a Nemo invocation.
	if filepath.Base(path) == annotationDependencyFileName {
		return annotation.DependencyGenerator.Owns(current)
	}
	return generatorID.Owns(current)
}
