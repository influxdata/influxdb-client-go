// Copyright 2020-2021 InfluxData, Inc. All rights reserved.
// Use of this source code is governed by MIT
// license that can be found in the LICENSE file.

package http

import (
	"context"
	ihttp "net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestService(t *testing.T) {
	srv := NewService("http://localhost:8086/aa/", "Token my-token", DefaultOptions())
	assert.Equal(t, "http://localhost:8086/aa/", srv.ServerURL())
	assert.Equal(t, "http://localhost:8086/aa/api/v2/", srv.ServerAPIURL())
	assert.Equal(t, "Token my-token", srv.Authorization())
}

func TestServiceParseHTTPError(t *testing.T) {
	tests := []struct {
		name        string
		contentType string
		header      string
		body        string
		code        string
		message     string
		expected    string
	}{
		{name: "JSONCodeMessage",
			contentType: "application/json; charset=utf-8",
			body:        `{"code":"invalid","message":"unable to parse 'a'"}`,
			code:        "invalid",
			message:     "unable to parse 'a'",
			expected:    "invalid: unable to parse 'a'"},
		{name: "JSONCodeMessageErr", // returned by Telegraf influxdb_v2_listener
			contentType: "application/json",
			header:      "metric parse error",
			body:        `{"code":"invalid","err":"metric parse error","message":"metric parse error","op":""}`,
			code:        "invalid",
			message:     "metric parse error",
			expected:    "invalid: metric parse error"},
		{name: "JSONErrorV1", // returned by InfluxDB 1.x
			contentType: "application/json",
			header:      "database not found",
			body:        `{"error":"database not found"}`,
			code:        "400 Bad Request",
			message:     "database not found",
			expected:    "400 Bad Request: database not found"},
		{name: "PlainText",
			contentType: "text/plain",
			body:        "bad things",
			code:        "400 Bad Request",
			message:     "bad things",
			expected:    "400 Bad Request: bad things"},
		{name: "EmptyBody",
			code:     "400 Bad Request",
			expected: "Unexpected status code 400"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(ihttp.HandlerFunc(func(w ihttp.ResponseWriter, r *ihttp.Request) {
				w.Header().Set("Content-Type", test.contentType)
				if test.header != "" {
					w.Header().Set("X-Influxdb-Error", test.header)
				}
				w.WriteHeader(ihttp.StatusBadRequest)
				_, _ = w.Write([]byte(test.body))
			}))
			defer server.Close()

			srv := NewService(server.URL, "", DefaultOptions())
			err := srv.DoPostRequest(context.Background(), server.URL, nil, nil, nil)
			require.NotNil(t, err)
			assert.NoError(t, err.Err)
			assert.Equal(t, ihttp.StatusBadRequest, err.StatusCode)
			assert.Equal(t, test.code, err.Code)
			assert.Equal(t, test.message, err.Message)
			assert.Equal(t, test.expected, err.Error())
		})
	}
}
