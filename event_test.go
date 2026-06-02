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
	"net"
	"strconv"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

const TestEventToSend = "Content-Length: 483\r\nContent-Type: text/event-plain\r\n\r\nMessage-Account: sip%3A1006%4010.0.1.250\r\nEvent-Name: MESSAGE_QUERY\r\nCore-UUID: 2130a7d1-c1f7-44cd-8fae-8ed5946f3cec\r\nFreeSWITCH-Hostname: localhost.localdomain\r\nFreeSWITCH-IPv4: 10.0.1.250\r\nFreeSWITCH-IPv6: 127.0.0.1\r\nEvent-Date-Local: 2007-12-16%2022%3A29%3A59\r\nEvent-Date-GMT: Mon,%2017%20Dec%202007%2004%3A29%3A59%20GMT\r\nEvent-Date-timestamp: 1197865799573052\r\nEvent-Calling-File: sofia_reg.c\r\nEvent-Calling-Function: sofia_reg_handle_register\r\nEvent-Calling-Line-Number: 603\r\n\r\n"

func TestEvent_readPlainEvent(t *testing.T) {
	server, client := net.Pipe()
	connection := newConnection(client, false, DefaultOptions)
	defer connection.Close()
	defer server.Close()
	defer client.Close()

	var wait sync.WaitGroup
	wait.Add(1)
	connection.RegisterEventListener(EventListenAll, func(event *Event) {
		assert.NotNil(t, event)
		assert.Equal(t, "MESSAGE_QUERY", event.GetName())
		assert.Len(t, event.Headers, 12)
		wait.Done()
	})

	_, err := server.Write([]byte(TestEventToSend))
	assert.Nil(t, err)
	wait.Wait()
}

func TestEvent_readJSONEvent(t *testing.T) {
	jsonBody := []byte(`{
		"Event-Name": "CHANNEL_CREATE",
		"Core-UUID": "abc123-def456",
		"FreeSWITCH-Hostname": "localhost",
		"FreeSWITCH-IPv4": "127.0.0.1",
		"Unique-ID": "call-uuid-12345",
		"variable_sip_from_user": "1000",
		"variable_sip_to_user": "1001",
		"Event-Date-Local": "2024-01-15 10:30:00"
	}`)

	event, err := readJSONEvent(jsonBody)
	assert.Nil(t, err)
	assert.NotNil(t, event)

	assert.Equal(t, "CHANNEL_CREATE", event.GetName())
	assert.Equal(t, "abc123-def456", event.GetHeader("Core-UUID"))
	assert.Equal(t, "localhost", event.GetHeader("FreeSWITCH-Hostname"))
	assert.Equal(t, "call-uuid-12345", event.GetHeader("Unique-ID"))

	assert.Equal(t, "1000", event.GetHeader("Variable_sip_from_user"))
	assert.Equal(t, "1001", event.GetHeader("Variable_sip_to_user"))
}

func TestEvent_readJSONEvent_WithBody(t *testing.T) {
	jsonBody := []byte(`{
		"Event-Name": "BACKGROUND_JOB",
		"Job-UUID": "job-123",
		"_body": "OK +12345678901"
	}`)

	event, err := readJSONEvent(jsonBody)
	assert.Nil(t, err)
	assert.NotNil(t, event)

	assert.Equal(t, "BACKGROUND_JOB", event.GetName())
	assert.Equal(t, "job-123", event.GetHeader("Job-UUID"))
	assert.Equal(t, "OK +12345678901", string(event.Body))
	assert.False(t, event.HasHeader("_body"))
}

func TestEvent_readJSONEvent_SpecialCharacters(t *testing.T) {
	jsonBody := []byte(`{
		"Event-Name": "CHANNEL_EXECUTE_COMPLETE",
		"variable_fish,(sticks)~_1": "some_value",
		"variable_weird[header]": "another_value",
		"Caller-Caller-ID-Name": "Test User"
	}`)

	event, err := readJSONEvent(jsonBody)
	assert.Nil(t, err)
	assert.NotNil(t, event)

	assert.Equal(t, "CHANNEL_EXECUTE_COMPLETE", event.GetName())
	assert.Equal(t, "some_value", event.GetHeader("Variable_fish,(sticks)~_1"))
	assert.Equal(t, "another_value", event.GetHeader("Variable_weird[header]"))
	assert.Equal(t, "Test User", event.GetHeader("Caller-Caller-ID-Name"))
}

func TestEvent_readJSONEvent_IssueSpecialCharacters(t *testing.T) {
	jsonBody := []byte(`{
		"Event-Name": "CHANNEL_DATA",
		"variable_fish,(sticks)~_1": "weird_but_valid",
		"variable_sip_h_X-Custom-Header": "custom_value",
		"variable_channel[0]_codec": "PCMU",
		"variable_url_encoded_%20space": "with space"
	}`)

	event, err := readJSONEvent(jsonBody)
	assert.Nil(t, err)
	assert.NotNil(t, event)

	assert.Equal(t, "CHANNEL_DATA", event.GetName())

	assert.Equal(t, "weird_but_valid", event.GetHeader("Variable_fish,(sticks)~_1"))
	assert.Equal(t, "PCMU", event.GetHeader("Variable_channel[0]_codec"))
	assert.Equal(t, "with space", event.GetHeader("Variable_url_encoded_%20space"))

	assert.True(t, event.HasHeader("Variable_fish,(sticks)~_1"))

	values, ok := event.Headers["Variable_sip_h_X-Custom-Header"]
	assert.True(t, ok)
	assert.Equal(t, "custom_value", values[0])
}

func TestEvent_readJSONEvent_NumericAndBoolValues(t *testing.T) {
	jsonBody := []byte(`{
		"Event-Name": "HEARTBEAT",
		"Up-Time": 12345.67,
		"Session-Count": 42,
		"Idle-CPU": true
	}`)

	event, err := readJSONEvent(jsonBody)
	assert.Nil(t, err)
	assert.NotNil(t, event)

	assert.Equal(t, "HEARTBEAT", event.GetName())
	assert.Equal(t, "12345.67", event.GetHeader("Up-Time"))
	assert.Equal(t, "42", event.GetHeader("Session-Count"))
	assert.Equal(t, "true", event.GetHeader("Idle-CPU"))
}

func TestEvent_readJSONEvent_ArrayValues(t *testing.T) {
	jsonBody := []byte(`{
		"Event-Name": "CUSTOM",
		"Event-Subclass": "test::event",
		"Multi-Value-Header": ["value1", "value2", "value3"]
	}`)

	event, err := readJSONEvent(jsonBody)
	assert.Nil(t, err)
	assert.NotNil(t, event)

	assert.Equal(t, "CUSTOM", event.GetName())
	values := event.Headers["Multi-Value-Header"]
	assert.Len(t, values, 3)
	assert.Equal(t, "value1", values[0])
	assert.Equal(t, "value2", values[1])
	assert.Equal(t, "value3", values[2])
}

func TestEvent_readJSONEvent_InvalidJSON(t *testing.T) {
	jsonBody := []byte(`{invalid json}`)

	event, err := readJSONEvent(jsonBody)
	assert.NotNil(t, err)
	assert.Nil(t, event)
}

func TestEvent_readJSONEvent_EmptyJSON(t *testing.T) {
	jsonBody := []byte(`{}`)

	event, err := readJSONEvent(jsonBody)
	assert.Nil(t, err)
	assert.NotNil(t, event)
	assert.Len(t, event.Headers, 0)
}

func TestEvent_readJSONEvent_FullIntegration(t *testing.T) {
	server, client := net.Pipe()
	connection := newConnection(client, false, DefaultOptions)
	defer connection.Close()
	defer server.Close()
	defer client.Close()

	jsonEvent := `{"Event-Name":"MESSAGE_QUERY","Core-UUID":"2130a7d1-c1f7-44cd-8fae-8ed5946f3cec","FreeSWITCH-Hostname":"localhost.localdomain","FreeSWITCH-IPv4":"10.0.1.250","Message-Account":"sip:1006@10.0.1.250","variable_sip_user":"1006"}`
	jsonEventLen := len(jsonEvent)

	var wait sync.WaitGroup
	wait.Add(1)
	connection.RegisterEventListener(EventListenAll, func(event *Event) {
		assert.NotNil(t, event)
		assert.Equal(t, "MESSAGE_QUERY", event.GetName())
		assert.Equal(t, "2130a7d1-c1f7-44cd-8fae-8ed5946f3cec", event.GetHeader("Core-UUID"))
		assert.Equal(t, "localhost.localdomain", event.GetHeader("FreeSWITCH-Hostname"))
		assert.Equal(t, "10.0.1.250", event.GetHeader("FreeSWITCH-IPv4"))
		assert.Equal(t, "sip:1006@10.0.1.250", event.GetHeader("Message-Account"))
		assert.Equal(t, "1006", event.GetHeader("Variable_sip_user"))
		wait.Done()
	})

	_, err := server.Write([]byte("Content-Length: " + strconv.Itoa(jsonEventLen) + "\r\nContent-Type: text/event-json\r\n\r\n" + jsonEvent))
	assert.Nil(t, err)
	wait.Wait()
}

func TestCanonicalJSONHeaderKey(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"event-name", "Event-Name"},
		{"Event-Name", "Event-Name"},
		{"core-uuid", "Core-Uuid"},
		{"Core-UUID", "Core-Uuid"},
		{"variable_sip_user", "Variable_sip_user"},
		{"variable_test_value", "Variable_test_value"},
		{"freeswitch-hostname", "Freeswitch-Hostname"},
		{"FreeSWITCH-Hostname", "Freeswitch-Hostname"},
		{"unique-id", "Unique-Id"},
		{"Unique-ID", "Unique-Id"},
		{"_body", "-Body"},
		{"", ""},
		{"a", "A"},
		{"ab", "Ab"},
		{"a-b", "A-B"},
		{"a_b", "A-B"},
	}

	for _, tc := range tests {
		t.Run(tc.input, func(t *testing.T) {
			result := canonicalJSONHeaderKey(tc.input)
			assert.Equal(t, tc.expected, result)
		})
	}
}
