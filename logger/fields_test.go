// Copyright (C) 2026 Kumo inc. and its affiliates. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//

package logger

import (
	"context"
	"testing"
)

func TestWithFieldsRoundTrip(t *testing.T) {
	ctx := WithFields(context.Background(), &Fields{RequestID: "rid-1", ClientIP: "1.2.3.4"})
	got := FromCtx(ctx)
	if got == nil || got.RequestID != "rid-1" || got.ClientIP != "1.2.3.4" {
		t.Fatalf("round-trip failed: %+v", got)
	}
}

func TestFromCtxNil(t *testing.T) {
	var nilCtx context.Context
	if FromCtx(nilCtx) != nil {
		t.Fatal("FromCtx(nil) should be nil")
	}
	if FromCtx(context.Background()) != nil {
		t.Fatal("FromCtx without fields should be nil")
	}
}

func TestGetRequestIDNilSafe(t *testing.T) {
	var f *Fields
	if f.GetRequestID() != "" {
		t.Fatal("nil Fields.GetRequestID should be empty")
	}
}
