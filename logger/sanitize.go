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
	"encoding/json"
	"net/http"
	"strings"

	"github.com/kumo-go/kmacore/global"
)

const (
	maskValue     = "***"
	truncatedMark = "[超出记录长度]"
	MultipartMark = "[文件]"
	// Fallback threshold when the configuration is not set.
	MaxBodyBytes = 1024
)

// AccessLogMaxBytes returns the maximum number of bytes recorded for request and response bodies
// in access logs and operation records.
// It first reads the zap.access-log-max-bytes configuration;
// if unset or <= 0, it falls back to MaxBodyBytes (1024).
func AccessLogMaxBytes() int {
	if global.KMA_CONFIG.Zap.AccessLogMaxBytes > 0 {
		return global.KMA_CONFIG.Zap.AccessLogMaxBytes
	}
	return MaxBodyBytes
}

// Request headers to redact (compared in lowercase).
var sensitiveHeaders = map[string]struct{}{
	"authorization": {}, "cookie": {}, "set-cookie": {}, "x-token": {},
}

func SanitizeHeaders(h http.Header) map[string]string {
	out := make(map[string]string, len(h))
	for k, v := range h {
		if _, ok := sensitiveHeaders[strings.ToLower(k)]; ok {
			out[k] = maskValue
			continue
		}
		out[k] = strings.Join(v, ",")
	}
	return out
}

func Truncate(s string, max int) string {
	if len(s) > max {
		return truncatedMark
	}
	return s
}

// Field names to redact in request and response bodies
// (normalized to lowercase with underscores and hyphens removed before comparison).
var sensitiveBodyKeys = map[string]struct{}{
	"password": {}, "newpassword": {}, "oldpassword": {}, "confirmpassword": {},
	"passwd": {}, "pwd": {}, "token": {}, "accesstoken": {}, "refreshtoken": {},
	"secret": {}, "clientsecret": {}, "apikey": {}, "privatekey": {}, "idcard": {},
}

func normalizeBodyKey(k string) string {
	k = strings.ToLower(k)
	k = strings.ReplaceAll(k, "_", "")
	k = strings.ReplaceAll(k, "-", "")
	return k
}

// SanitizeBody performs field-level redaction on JSON request and response bodies.
// It matches sensitive field names such as password, token, and secret,
// replacing their values with a mask. Only JSON is processed. Non-JSON bodies
// and parsing failures are returned unchanged, ensuring that redaction never
// interferes with log recording (e.g. when the body contains truncated, invalid JSON).
func SanitizeBody(contentType, body string) string {
	if body == "" || !strings.Contains(strings.ToLower(contentType), "json") {
		return body
	}
	var v any
	if err := json.Unmarshal([]byte(body), &v); err != nil {
		return body
	}
	maskSensitiveBody(v)
	out, err := json.Marshal(v)
	if err != nil {
		return body
	}
	return string(out)
}

func maskSensitiveBody(v any) {
	switch t := v.(type) {
	case map[string]any:
		for k, val := range t {
			if _, ok := sensitiveBodyKeys[normalizeBodyKey(k)]; ok {
				t[k] = maskValue
				continue
			}
			maskSensitiveBody(val)
		}
	case []any:
		for _, item := range t {
			maskSensitiveBody(item)
		}
	}
}
