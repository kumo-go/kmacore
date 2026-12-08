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

import "context"

type ctxKey struct{}

// Log field name constants shared by Builder output and extraction in core/internal/zap_core,
// avoiding implicit coupling through string literals.
// Names follow the corresponding OTel semantic conventions in snake_case:
// trace_id/span_id ↔ W3C Trace Context, http_method ↔ http.request.method,
// http_path ↔ url.path, client_ip ↔ client.address.
const (
	FieldMod          = "mod"
	FieldRequestID    = "request_id"
	FieldTraceID      = "trace_id"
	FieldSpanID       = "span_id"
	FieldParentSpanID = "parent_span_id"
	FieldDeviceID     = "device_id"
	FieldClientIP     = "client_ip"
	FieldHTTPMethod   = "http_method"
	FieldHTTPPath     = "http_path"
	FieldErrorMsg     = "error_msg"
	FieldErrorStack   = "error_stack"
	FieldDetail       = "detail"
)

// Fields 请求级身份字段，由 request-meta 中间件注入 ctx
type Fields struct {
	RequestID    string
	TraceID      string
	SpanID       string // 本请求 server span(W3C 16hex),由 request-meta 生成
	ParentSpanID string // 上游 traceparent 的 span-id 段,无上游则空
	DeviceID     string
	ClientIP     string
	HTTPMethod   string
	HTTPPath     string
}

func WithFields(ctx context.Context, f *Fields) context.Context {
	return context.WithValue(ctx, ctxKey{}, f)
}

func FromCtx(ctx context.Context) *Fields {
	if ctx == nil {
		return nil
	}
	f, _ := ctx.Value(ctxKey{}).(*Fields)
	return f
}

func (f *Fields) GetRequestID() string {
	if f == nil {
		return ""
	}
	return f.RequestID
}

func (f *Fields) GetTraceID() string {
	if f == nil {
		return ""
	}
	return f.TraceID
}

func (f *Fields) GetSpanID() string {
	if f == nil {
		return ""
	}
	return f.SpanID
}

func (f *Fields) GetDeviceID() string {
	if f == nil {
		return ""
	}
	return f.DeviceID
}
