// SynLZ decompression is adapted from Synopse SynLZ Compression.
// Original source: https://github.com/synopse/mORMot/blob/master/SynLZ.pas
// SPDX-License-Identifier: MPL-1.1 OR GPL-2.0-or-later OR LGPL-2.1-or-later
//
// Synopse SynLZ Compression. Copyright (c) Arnaud Bouchez
// Synopse Informatique - https://synopse.info
//
// Version: MPL 1.1/GPL 2.0/LGPL 2.1
//
// The contents of this file are subject to the Mozilla Public License Version
// 1.1 (the "License"); you may not use this file except in compliance with
// the License. You may obtain a copy of the License at
// https://www.mozilla.org/MPL/1.1/
//
// Software distributed under the License is distributed on an "AS IS" basis,
// WITHOUT WARRANTY OF ANY KIND, either express or implied. See the License
// for the specific language governing rights and limitations under the License.
//
// The Original Code is Synopse SynLZ Compression.
// The Initial Developer of the Original Code is Arnaud Bouchez.
// Portions created by the Initial Developer are Copyright (c)
// the Initial Developer. All Rights Reserved.
//
// Alternatively, the contents of this file may be used under the terms of
// either the GNU General Public License Version 2 or later (the "GPL"), or
// the GNU Lesser General Public License Version 2.1 or later (the "LGPL"),
// in which case the provisions of the GPL or the LGPL are applicable instead
// of those above. A recipient may use this file under the terms of any one
// of the MPL, the GPL or the LGPL.

// Package synlz decompresses data encoded by Synopse SynLZ's first algorithm.
package synlz

import (
	"encoding/binary"
	"errors"
)

// ErrInvalidData indicates malformed or truncated compressed data.
var ErrInvalidData = errors.New("synlz: invalid compressed data")

// Decompress decodes data produced by SynLZcompress1.
func Decompress(src []byte) ([]byte, error) {
	if len(src) < 2 {
		return nil, ErrInvalidData
	}
	header := binary.LittleEndian.Uint16(src)
	size := int(header)
	pos := 2
	if header&0x8000 != 0 {
		if len(src) < 4 {
			return nil, ErrInvalidData
		}
		size = int(header&0x7fff) | int(binary.LittleEndian.Uint16(src[2:]))<<15
		pos = 4
	}
	if size == 0 {
		if pos != len(src) {
			return nil, ErrInvalidData
		}
		return []byte{}, nil
	}
	// A three-byte back-reference can expand to at most 273 bytes.
	if uint64(size) > uint64(len(src))*91 {
		return nil, ErrInvalidData
	}

	capacity := len(src)
	if capacity > size {
		capacity = size
	}
	dst := make([]byte, 0, capacity)
	var offsets [4096]int // Stored as position + 1; zero means unset.
	lastHashed := -1
	var control uint32
	bits := 32

	for len(dst) < size {
		if bits == 32 {
			if len(src)-pos < 4 {
				return nil, ErrInvalidData
			}
			control = binary.LittleEndian.Uint32(src[pos:])
			pos += 4
			bits = 0
		}
		if control&1 == 0 {
			if pos >= len(src) {
				return nil, ErrInvalidData
			}
			dst = append(dst, src[pos])
			pos++
			if lastHashed < len(dst)-3 {
				lastHashed++
				offsets[synLZHash(dst[lastHashed:])] = lastHashed + 1
			}
		} else {
			if len(src)-pos < 2 {
				return nil, ErrInvalidData
			}
			match := binary.LittleEndian.Uint16(src[pos:])
			pos += 2
			length := int(match&15) + 2
			if length == 2 {
				if pos >= len(src) {
					return nil, ErrInvalidData
				}
				length = int(src[pos]) + 18
				pos++
			}
			start := len(dst)
			offset := offsets[match>>4] - 1
			if offset < 0 || offset >= start || length > size-start {
				return nil, ErrInvalidData
			}
			for i := 0; i < length; i++ {
				dst = append(dst, dst[offset+i])
			}
			for lastHashed < start {
				lastHashed++
				offsets[synLZHash(dst[lastHashed:])] = lastHashed + 1
			}
			lastHashed = len(dst) - 1
		}
		control >>= 1
		bits++
	}

	// SynLZcompress1 reserves an empty control word after every 32 tokens.
	if pos != len(src) && !(bits == 32 && len(src)-pos == 4 && binary.LittleEndian.Uint32(src[pos:]) == 0) {
		return nil, ErrInvalidData
	}
	return dst, nil
}

func synLZHash(b []byte) uint16 {
	// Only the first three bytes affect the lower 12 bits of the hash.
	v := uint32(b[0]) | uint32(b[1])<<8 | uint32(b[2])<<16
	return uint16((v ^ (v >> 12)) & 4095)
}
