/*
 * Copyright (c) 2020 Percipia
 *
 * This Source Code Form is subject to the terms of the Mozilla Public
 * License, v. 2.0. If a copy of the MPL was not distributed with this
 * file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * Contributor(s):
 * Andrew Querol <aquerol@percipia.com>
 */
package eslgo

import (
	"bufio"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestReadFreeSWITCHHeaders(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected map[string]string
	}{
		{
			name:  "standard headers",
			input: "Event-Name: CHANNEL_DATA\r\nContent-Type: text/plain\r\n\r\n",
			expected: map[string]string{
				"Event-Name":   "CHANNEL_DATA",
				"Content-Type": "text/plain",
			},
		},
		{
			name:  "parentheses comma tilde - issue 45 example",
			input: "variable_fish,(sticks)~_1: fish_value\r\nEvent-Name: TEST\r\n\r\n",
			expected: map[string]string{
				"variable_fish,(sticks)~_1": "fish_value",
				"Event-Name":               "TEST",
			},
		},
		{
			name:  "square brackets",
			input: "variable_test[0]: value0\r\nvariable_test[1]: value1\r\n\r\n",
			expected: map[string]string{
				"variable_test[0]": "value0",
				"variable_test[1]": "value1",
			},
		},
		{
			name:  "at symbol",
			input: "variable_user@domain: test\r\n\r\n",
			expected: map[string]string{
				"variable_user@domain": "test",
			},
		},
		{
			name:  "semicolon in header name",
			input: "variable_semi;test: value\r\n\r\n",
			expected: map[string]string{
				"variable_semi;test": "value",
			},
		},
		{
			name:  "equals sign in header name",
			input: "variable_foo=bar: value\r\n\r\n",
			expected: map[string]string{
				"variable_foo=bar": "value",
			},
		},
		{
			name:  "question mark in header name",
			input: "variable_test?: value\r\n\r\n",
			expected: map[string]string{
				"variable_test?": "value",
			},
		},
		{
			name:  "asterisk in header name",
			input: "variable_test*: value\r\n\r\n",
			expected: map[string]string{
				"variable_test*": "value",
			},
		},
		{
			name:  "slash in header name",
			input: "variable_path/to/file: value\r\n\r\n",
			expected: map[string]string{
				"variable_path/to/file": "value",
			},
		},
		{
			name:  "value with leading whitespace trimmed",
			input: "Event-Name:   CHANNEL_DATA\r\n\r\n",
			expected: map[string]string{
				"Event-Name": "CHANNEL_DATA",
			},
		},
		{
			name:  "value with colon",
			input: "variable_time: 12:30:00\r\n\r\n",
			expected: map[string]string{
				"variable_time": "12:30:00",
			},
		},
		{
			name:  "empty value",
			input: "variable_empty:\r\n\r\n",
			expected: map[string]string{
				"variable_empty": "",
			},
		},
		{
			name:     "empty headers",
			input:    "\r\n",
			expected: map[string]string{},
		},
		{
			name:  "LF only line endings",
			input: "Event-Name: TEST\nvariable_test: value\n\n",
			expected: map[string]string{
				"Event-Name":    "TEST",
				"variable_test": "value",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := bufio.NewReader(strings.NewReader(tt.input))
			headers, err := readFreeSWITCHHeaders(reader)

			assert.NoError(t, err)

			for key, expectedValue := range tt.expected {
				assert.Equal(t, expectedValue, headers.Get(key), "Header %s mismatch", key)
			}

			// Verify no extra headers beyond what we expected
			assert.Equal(t, len(tt.expected), len(headers), "Header count mismatch")
		})
	}
}

func TestReadFreeSWITCHHeaders_MultipleValues(t *testing.T) {
	input := "X-Custom: value1\r\nX-Custom: value2\r\n\r\n"
	reader := bufio.NewReader(strings.NewReader(input))
	headers, err := readFreeSWITCHHeaders(reader)

	assert.NoError(t, err)
	values := headers["X-Custom"]
	assert.Len(t, values, 2)
	assert.Equal(t, "value1", values[0])
	assert.Equal(t, "value2", values[1])
}
