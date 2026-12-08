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
	"net/http"
	"testing"
)

func newOutboundReq(t *testing.T) *http.Request {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, "http://downstream/api", nil)
	if err != nil {
		t.Fatal(err)
	}
	return req
}

func TestInjectTraceHeaders(t *testing.T) {
	tid, sid := NewTraceID(), NewSpanID()
	ctx := WithFields(context.Background(), &Fields{RequestID: "rid-1", TraceID: tid, SpanID: sid})
	req := newOutboundReq(t)
	InjectTraceHeaders(ctx, req)

	if req.Header.Get("X-Request-Id") != "rid-1" || req.Header.Get("X-Trace-Id") != tid {
		t.Fatalf("id headers wrong: %+v", req.Header)
	}
	gotTid, gotSid, ok := ParseTraceparent(req.Header.Get("traceparent"))
	if !ok || gotTid != tid {
		t.Fatalf("traceparent should carry same trace id: %q", req.Header.Get("traceparent"))
	}
	// The parent segment must reference the current server span (whose span_id has already been
	// persisted in this process's logs), so downstream parent_span_id values can be precisely
	// joined back to upstream logs. Never generate a ghost span on the fly.
	if gotSid != sid {
		t.Fatalf("traceparent parent segment should be the current server span %q, got %q", sid, gotSid)
	}
}

func TestInjectTraceHeadersMissingSpanFallsBack(t *testing.T) {
	tid := NewTraceID()
	// A valid traceparent must still be constructed when ctx contains no span
	// (e.g. Fields not created from request metadata).
	ctx := WithFields(context.Background(), &Fields{RequestID: "rid-3", TraceID: tid})
	req := newOutboundReq(t)
	InjectTraceHeaders(ctx, req)
	gotTid, gotSid, ok := ParseTraceparent(req.Header.Get("traceparent"))
	if !ok || gotTid != tid || gotSid == "" {
		t.Fatalf("missing span should fall back to generated span id: %q", req.Header.Get("traceparent"))
	}
}

func TestInjectTraceHeadersNoFields(t *testing.T) {
	req := newOutboundReq(t)
	InjectTraceHeaders(context.Background(), req)
	if len(req.Header) != 0 {
		t.Fatalf("no fields in ctx should inject nothing: %+v", req.Header)
	}
}

func TestInjectTraceHeadersNonW3CTraceID(t *testing.T) {
	ctx := WithFields(context.Background(), &Fields{RequestID: "rid-2", TraceID: "legacy-gateway-id"})
	req := newOutboundReq(t)
	InjectTraceHeaders(ctx, req)
	if req.Header.Get("X-Trace-Id") != "legacy-gateway-id" {
		t.Fatal("X-Trace-Id should pass through")
	}
	if req.Header.Get("traceparent") != "" {
		t.Fatalf("non-W3C trace id must not produce traceparent: %q", req.Header.Get("traceparent"))
	}
}
