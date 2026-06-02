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
	"bytes"
	"net/textproto"
)

// readFreeSWITCHHeaders parses headers using FreeSWITCH's lenient format.
// Unlike RFC 7230 MIME headers, FreeSWITCH allows special characters like
// parentheses, commas, and tildes in header names (e.g., "variable_fish,(sticks)~_1").
// This parser accepts any printable ASCII character in header names except colon.
func readFreeSWITCHHeaders(r *bufio.Reader) (textproto.MIMEHeader, error) {
	headers := make(textproto.MIMEHeader)

	for {
		line, err := r.ReadBytes('\n')
		if err != nil {
			return headers, err
		}

		// Trim trailing \r\n or \n
		line = bytes.TrimRight(line, "\r\n")

		// Empty line signals end of headers
		if len(line) == 0 {
			break
		}

		// Find the colon separator
		keyBytes, valueBytes, found := bytes.Cut(line, []byte{':'})
		if !found {
			// No colon found - skip malformed line (matches FreeSWITCH's lenient behavior)
			continue
		}

		key := string(keyBytes)
		value := string(bytes.TrimLeft(valueBytes, " \t"))

		// Use canonical form for the key to maintain compatibility with existing code
		// that uses textproto.CanonicalMIMEHeaderKey for lookups
		canonicalKey := textproto.CanonicalMIMEHeaderKey(key)
		headers[canonicalKey] = append(headers[canonicalKey], value)
	}

	return headers, nil
}
