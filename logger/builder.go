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

	"github.com/kumo-go/kmacore/global"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// callerSkip skips the Builder wrapper frames (log + level method = 2), so the caller points to the actual call site.
// If TestBuilderCallerPointsToCallSite fails, adjust this value based on the caller reported in the error.
const callerSkip = 2

type Builder struct {
	ctx       context.Context
	mod       string
	fields    []zap.Field
	detail    any
	hasDetail bool
	err       error
}

// WithCtx is the entry point for request-scoped logging.
func WithCtx(ctx context.Context) *Builder { return &Builder{ctx: ctx} }

// Bg provides a fallback without a context (startup, timers, CLI, and utilities).
func Bg() *Builder { return &Builder{} }

func (b *Builder) Mod(mod string) *Builder { b.mod = mod; return b }

func (b *Builder) Field(key string, val any) *Builder {
	b.fields = append(b.fields, zap.Any(key, val))
	return b
}

func (b *Builder) Err(err error) *Builder { b.err = err; return b }

func (b *Builder) assemble() []zap.Field {
	f := make([]zap.Field, 0, len(b.fields)+10)
	f = append(f, b.fields...)
	f = append(f, zap.String(FieldMod, b.mod))

	fields := FromCtx(b.ctx)
	if fields == nil {
		fields = &Fields{}
	}
	f = append(f,
		zap.String(FieldRequestID, fields.RequestID),
		zap.String(FieldTraceID, fields.TraceID),
		zap.String(FieldDeviceID, fields.DeviceID),
		zap.String(FieldClientIP, fields.ClientIP),
		zap.String(FieldHTTPMethod, fields.HTTPMethod),
		zap.String(FieldHTTPPath, fields.HTTPPath),
	)
	// Span fields are included only when non-empty to avoid empty fields in logs outside request flows.
	if fields.SpanID != "" {
		f = append(f, zap.String(FieldSpanID, fields.SpanID))
	}
	if fields.ParentSpanID != "" {
		f = append(f, zap.String(FieldParentSpanID, fields.ParentSpanID))
	}
	if b.err != nil {
		f = append(f, zap.String(FieldErrorMsg, b.err.Error()), zap.Stack(FieldErrorStack))
	}
	if b.hasDetail {
		f = append(f, zap.Any(FieldDetail, b.detail))
	}
	return f
}

func (b *Builder) log(lvl zapcore.Level, msg string) {
	l := global.KMA_LOG.WithOptions(zap.AddCallerSkip(callerSkip))
	if ce := l.Check(lvl, msg); ce != nil {
		ce.Write(b.assemble()...)
	}
}

func (b *Builder) Info(msg string)  { b.log(zapcore.InfoLevel, msg) }
func (b *Builder) Warn(msg string)  { b.log(zapcore.WarnLevel, msg) }
func (b *Builder) Error(msg string) { b.log(zapcore.ErrorLevel, msg) }
func (b *Builder) Debug(msg string) { b.log(zapcore.DebugLevel, msg) }

// Detail methods call log directly (without going through Info),
// ensuring caller depth matches that of the non-Detail methods.
func (b *Builder) InfoDetail(msg string, detail any) {
	b.detail, b.hasDetail = detail, true
	b.log(zapcore.InfoLevel, msg)
}
func (b *Builder) WarnDetail(msg string, detail any) {
	b.detail, b.hasDetail = detail, true
	b.log(zapcore.WarnLevel, msg)
}
func (b *Builder) ErrorDetail(msg string, detail any) {
	b.detail, b.hasDetail = detail, true
	b.log(zapcore.ErrorLevel, msg)
}
func (b *Builder) DebugDetail(msg string, detail any) {
	b.detail, b.hasDetail = detail, true
	b.log(zapcore.DebugLevel, msg)
}
