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

package environment_test

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"

	gosr "github.com/longxi-go/gosr/pkg/environment"
	env "github.com/longxi-go/nemo/pkg/environment"
	"github.com/longxi-go/nemo/pkg/source"
)

func TestOSFailureDiagnostics(t *testing.T) {
	const name = "NEMO_DIAGNOSTIC_ BAD\t"
	t.Setenv(name, "private-environment-value")
	p, err := source.NewOS("process", "NEMO_DIAGNOSTIC_")
	if err != nil {
		t.Fatal(err)
	}
	_, err = env.New(context.Background(), env.WithProviders(p))
	var detail *gosr.Error
	if !errors.As(err, &detail) || !errors.Is(err, &gosr.Error{
		Code: gosr.InvalidKey,
	}) {
		t.Fatal("key validation identity was lost", err)
	}
	if detail.Origin.Source != "process" || detail.Origin.Resource != "os.Environ" ||
		!strings.Contains(err.Error(), strconv.Quote(name)) ||
		strings.Contains(err.Error(), "private-environment-value") || strings.ContainsAny(err.Error(), "\t\n") {
		t.Fatalf("missing or unsafe source diagnostic: %v", err)
	}
}

func TestProviderFailureDoesNotPrintCause(t *testing.T) {
	const secret = "private-provider-error"
	cause := errors.New(secret)
	p := &provider{
		err: &gosr.Error{
			Code: gosr.SourceFailed,
			Key:  "safe.key",
			Origin: gosr.Origin{
				Source:   "remote",
				Resource: "config",
			},
			Message: secret,
			Cause:   cause,
		},
	}
	_, err := env.New(context.Background(), env.WithProviders(p))
	var detail *gosr.Error
	if !errors.As(err, &detail) || !errors.Is(err, cause) || detail.Key != "safe.key" ||
		detail.Origin.Source != "remote" || strings.Contains(err.Error(), secret) {
		t.Fatalf("provider metadata was lost or its cause was disclosed: %v", err)
	}
}
