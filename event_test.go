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
	"github.com/stretchr/testify/assert"
	"net"
	"sync"
	"testing"
)

const TestEventToSend = "Content-Length: 483\r\nContent-Type: text/event-plain\r\n\r\nMessage-Account: sip%3A1006%4010.0.1.250\r\nEvent-Name: MESSAGE_QUERY\r\nCore-UUID: 2130a7d1-c1f7-44cd-8fae-8ed5946f3cec\r\nFreeSWITCH-Hostname: localhost.localdomain\r\nFreeSWITCH-IPv4: 10.0.1.250\r\nFreeSWITCH-IPv6: 127.0.0.1\r\nEvent-Date-Local: 2007-12-16%2022%3A29%3A59\r\nEvent-Date-GMT: Mon,%2017%20Dec%202007%2004%3A29%3A59%20GMT\r\nEvent-Date-timestamp: 1197865799573052\r\nEvent-Calling-File: sofia_reg.c\r\nEvent-Calling-Function: sofia_reg_handle_register\r\nEvent-Calling-Line-Number: 603\r\n\r\n"

// TestEventWithSpecialCharacters tests that FreeSWITCH variable names with special
// characters are parsed correctly. FreeSWITCH allows characters like parentheses,
// commas, tildes, and other special characters in variable names that would be
// rejected by RFC 7230 MIME header parsing.
// See: https://github.com/percipia/eslgo/issues/45
const TestEventWithSpecialChars = "Content-Length: 356\r\nContent-Type: text/event-plain\r\n\r\nEvent-Name: CHANNEL_DATA\r\nvariable_fish,(sticks)~_1: fish_value\r\nvariable_test[brackets]: bracket_value\r\nvariable_with@symbol: at_value\r\nvariable_semi;colon: semi_value\r\nvariable_equals=sign: equals_value\r\nvariable_quote\"test: quote_value\r\nvariable_asterisk*test: asterisk_value\r\nvariable_slash/test: slash_value\r\nvariable_question?test: question_value\r\n\r\n"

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

func TestEvent_readPlainEventWithSpecialCharacters(t *testing.T) {
	server, client := net.Pipe()
	connection := newConnection(client, false, DefaultOptions)
	defer connection.Close()
	defer server.Close()
	defer client.Close()

	var wait sync.WaitGroup
	wait.Add(1)
	connection.RegisterEventListener(EventListenAll, func(event *Event) {
		assert.NotNil(t, event)
		assert.Equal(t, "CHANNEL_DATA", event.GetName())

		// Test that special character variable names are parsed correctly
		// These would fail with the standard MIME parser

		// Parentheses, comma, and tilde - the original issue example
		assert.True(t, event.HasHeader("variable_fish,(sticks)~_1"), "Header with parentheses, comma, and tilde should exist")
		assert.Equal(t, "fish_value", event.GetHeader("variable_fish,(sticks)~_1"))

		// Square brackets
		assert.True(t, event.HasHeader("variable_test[brackets]"), "Header with square brackets should exist")
		assert.Equal(t, "bracket_value", event.GetHeader("variable_test[brackets]"))

		// At symbol
		assert.True(t, event.HasHeader("variable_with@symbol"), "Header with @ symbol should exist")
		assert.Equal(t, "at_value", event.GetHeader("variable_with@symbol"))

		// Semicolon (note: only first colon is treated as separator)
		assert.True(t, event.HasHeader("variable_semi;colon"), "Header with semicolon should exist")
		assert.Equal(t, "semi_value", event.GetHeader("variable_semi;colon"))

		// Equals sign
		assert.True(t, event.HasHeader("variable_equals=sign"), "Header with equals sign should exist")
		assert.Equal(t, "equals_value", event.GetHeader("variable_equals=sign"))

		// Quote
		assert.True(t, event.HasHeader("variable_quote\"test"), "Header with quote should exist")
		assert.Equal(t, "quote_value", event.GetHeader("variable_quote\"test"))

		// Asterisk
		assert.True(t, event.HasHeader("variable_asterisk*test"), "Header with asterisk should exist")
		assert.Equal(t, "asterisk_value", event.GetHeader("variable_asterisk*test"))

		// Forward slash
		assert.True(t, event.HasHeader("variable_slash/test"), "Header with slash should exist")
		assert.Equal(t, "slash_value", event.GetHeader("variable_slash/test"))

		// Question mark
		assert.True(t, event.HasHeader("variable_question?test"), "Header with question mark should exist")
		assert.Equal(t, "question_value", event.GetHeader("variable_question?test"))

		wait.Done()
	})

	_, err := server.Write([]byte(TestEventWithSpecialChars))
	assert.Nil(t, err)
	wait.Wait()
}
