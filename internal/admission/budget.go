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

package admission

import (
	"context"
	"math"

	gosr "github.com/longxi-go/gosr/pkg/environment"
	"github.com/longxi-go/nemo/pkg/limits"
)

// Budget counts resource use for one candidate. It checks values before
// adding traversal work so wide collections cannot exceed the node limit first.
type Budget struct {
	ctx          context.Context
	policy       limits.Policy
	nodes        int64
	bytes        int64
	byteResource limits.Resource
	byteLimit    int64
}

// New creates a candidate-local, non-concurrent budget. ctx must be non-nil,
// policy must already be validated, and resolved selects the expanded-byte budget.
func New(ctx context.Context, policy limits.Policy, resolved bool) *Budget {
	resource, maximum := limits.ValueBytes, policy.MaxValueBytes
	if resolved {
		resource, maximum = limits.ResolvedBytes, policy.MaxResolvedBytes
	}
	return &Budget{
		ctx:          ctx,
		policy:       policy,
		byteResource: resource,
		byteLimit:    maximum,
	}
}

// Bytes charges a nonnegative byte count; a failure leaves the byte count unchanged.
func (b *Budget) Bytes(count int) error {
	if err := b.ctx.Err(); err != nil {
		return err
	}
	if int64(count) > b.byteLimit-b.bytes {
		observed := int64(math.MaxInt64)
		if int64(count) <= math.MaxInt64-b.bytes {
			observed = b.bytes + int64(count)
		}
		return &limits.ExceededError{
			Resource: b.byteResource,
			Limit:    b.byteLimit,
			Observed: observed,
		}
	}
	b.bytes += int64(count)
	return nil
}

// Property charges an address and its value tree against this shared budget.
// A failed traversal may consume budget; discard the candidate after failure.
func (b *Budget) Property(key string, value gosr.Value) error {
	if err := b.Bytes(len(key)); err != nil {
		return err
	}
	return b.Value(value)
}

type frame struct {
	value gosr.Value
	depth int
}

func (b *Budget) admit(value gosr.Value, depth int) error {
	if err := b.ctx.Err(); err != nil {
		return err
	}
	if err := limits.Check(limits.ValueDepth, int64(depth), int64(b.policy.MaxValueDepth)); err != nil {
		return err
	}
	if err := limits.Check(limits.ValueNodes, b.nodes+1, int64(b.policy.MaxValueNodes)); err != nil {
		return err
	}
	b.nodes++
	if text, ok := value.Scalar(); ok {
		return b.Bytes(len(text))
	}
	return nil
}

// Value counts every occurrence, including repeated immutable subvalues.
func (b *Budget) Value(value gosr.Value) error {
	// 1. Admit the root before allocating traversal work.
	if err := b.admit(value, 0); err != nil {
		return err
	}
	stack := []frame{
		{
			value: value,
		},
	}
	// 2. Check each container width before enqueueing children. Admitted child
	// frames already count toward the shared node total while waiting in the stack.
	for len(stack) > 0 {
		current := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if err := limits.Check(limits.ValueNodes, b.nodes+int64(current.value.Len()), int64(b.policy.MaxValueNodes)); err != nil {
			return err
		}
		for _, child := range current.value.Elements() {
			if err := b.admit(child, current.depth+1); err != nil {
				return err
			}
			stack = append(stack, frame{
				value: child,
				depth: current.depth + 1,
			})
		}
		for name, child := range current.value.Members() {
			if err := b.Bytes(len(name)); err != nil {
				return err
			}
			if err := b.admit(child, current.depth+1); err != nil {
				return err
			}
			stack = append(stack, frame{
				value: child,
				depth: current.depth + 1,
			})
		}
	}
	return nil
}
