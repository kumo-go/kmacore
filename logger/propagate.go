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
)

// InjectTraceHeaders injects the current request's trace identifiers into outbound HTTP headers,
// allowing downstream services on any platform to continue the same trace using W3C Trace Context.
// The parent segment of traceparent directly carries the current server span (this process has
// already persisted the span_id in its logs, allowing downstream parent_span_id values to be
// precisely joined back to it). A new span is generated only when ctx does not contain a valid
// span, avoiding "ghost spans" with no corresponding log records anywhere in the trace.
// If ctx contains no trace context, no headers are injected. If trace_id is not in W3C format
// (e.g. a custom ID propagated from a legacy gateway), only X-Request-Id and X-Trace-Id are
// injected; traceparent is not constructed to avoid producing an invalid header.
func InjectTraceHeaders(ctx context.Context, req *http.Request) {
	if req == nil {
		return
	}
	f := FromCtx(ctx)
	if f == nil {
		return
	}
	if f.RequestID != "" {
		req.Header.Set("X-Request-Id", f.RequestID)
	}
	if f.TraceID == "" {
		return
	}
	req.Header.Set("X-Trace-Id", f.TraceID)
	if IsValidTraceID(f.TraceID) {
		spanID := f.SpanID
		if !isLowerHex(spanID, spanIDHexLen) || isAllZero(spanID) {
			spanID = NewSpanID()
		}
		req.Header.Set("traceparent", BuildTraceparent(f.TraceID, spanID))
	}
}
