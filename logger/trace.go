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
	"crypto/rand"
	"encoding/hex"
	"strings"
)

// Pure-logic implementation of W3C Trace Context (https://www.w3.org/TR/trace-context/),
// with zero external dependencies.
// A trace-id is 16 bytes (32 lowercase hexadecimal characters), and a span-id is
// 8 bytes (16 lowercase hexadecimal characters). All-zero IDs are invalid.
// Generated IDs use the native formats supported by OTel, Datadog, SkyWalking,
// and other tracing backends, allowing integration with any observability platform
// without requiring changes to instrumentation.

const (
	traceIDHexLen = 32
	spanIDHexLen  = 16
)

// NewTraceID generates a W3C-compliant trace-id (32 lowercase hexadecimal characters).
func NewTraceID() string { return randomHex(16) }

// NewSpanID generates a W3C-compliant span-id (16 lowercase hexadecimal characters).
func NewSpanID() string { return randomHex(8) }

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b) // crypto/rand is guaranteed not to fail in practice starting with Go 1.24.
	return hex.EncodeToString(b)
}

// ParseTraceparent parses and strictly validates the traceparent header
// (format: version-traceid-spanid-flags).
// The entire header is rejected if any component is invalid (length, non-lowercase
// hexadecimal characters, all-zero trace/span IDs, or version=ff),
// preventing malformed upstream headers from contaminating trace identifiers.
// Version 00 requires exactly 4 components. For higher versions, additional
// trailing components are allowed according to W3C forward-compatibility rules;
// only the first 4 components are used.
func ParseTraceparent(s string) (traceID, parentSpanID string, ok bool) {
	parts := strings.Split(s, "-")
	if len(parts) < 4 {
		return "", "", false
	}
	version, tid, sid, flags := parts[0], parts[1], parts[2], parts[3]
	if !isLowerHex(version, 2) || version == "ff" {
		return "", "", false
	}
	if version == "00" && len(parts) != 4 {
		return "", "", false
	}
	if !isLowerHex(tid, traceIDHexLen) || isAllZero(tid) {
		return "", "", false
	}
	if !isLowerHex(sid, spanIDHexLen) || isAllZero(sid) {
		return "", "", false
	}
	if !isLowerHex(flags, 2) {
		return "", "", false
	}
	return tid, sid, true
}

// Builds a version 00 traceparent header with the sampled flag set.
func BuildTraceparent(traceID, spanID string) string {
	return "00-" + traceID + "-" + spanID + "-01"
}

// IsValidTraceID checks whether a value is a valid W3C trace-id
// (32 lowercase hexadecimal characters, not all zeros).
// Used to determine whether a propagated X-Trace-Id can be written back into traceparent.
func IsValidTraceID(s string) bool { return isLowerHex(s, traceIDHexLen) && !isAllZero(s) }

// HeaderIDMaxLen matches the varchar(64) column width of request_id and trace_id
// in sys_errors/sys_operation_records. Values exceeding this limit cause the entire
// INSERT to fail under MySQL strict mode. The error-log persistence path silently
// discards such failures, resulting in error records being silently lost precisely
// for requests that encounter errors.
const HeaderIDMaxLen = 64

// SaneHeaderID validates loosely propagated upstream identifier headers
// (X-Request-Id/X-Trace-Id): non-empty, within the database column length limit,
// and containing only visible ASCII characters.
// Invalid values are treated as if no upstream identifier were provided,
// allowing the caller to generate a new local identifier and preventing
// oversized or malformed values from contaminating logs and database records.
// Shared by the main service's request-meta middleware and the MCP process.
func SaneHeaderID(s string) bool {
	if s == "" || len(s) > HeaderIDMaxLen {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] <= 0x20 || s[i] > 0x7e {
			return false
		}
	}
	return true
}

func isLowerHex(s string, n int) bool {
	if len(s) != n {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

func isAllZero(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] != '0' {
			return false
		}
	}
	return true
}
