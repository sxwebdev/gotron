package abi

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math/big"

	"github.com/sxwebdev/gotron/pkg/tronutils"
)

// ErrInvalidEncoding indicates a malformed or non-canonical ABI payload.
var ErrInvalidEncoding = errors.New("invalid ABI encoding")

// Unpack decodes canonical ABI data without a selector. Integers are *big.Int,
// addresses are base58 strings, byte strings are []byte, and arrays are []any.
func (args Arguments) Unpack(data []byte) ([]any, error) {
	// Event topics are carried separately from the log's data payload.
	args = args.NonIndexed()
	types, err := args.types()
	if err != nil {
		return nil, err
	}
	values, n, err := decodeSequence(types, len(args), data)
	if err != nil {
		return nil, err
	}
	if n != len(data) {
		return nil, fmt.Errorf("%w: trailing data", ErrInvalidEncoding)
	}
	return values, nil
}

// Read static values and offsets first. Dynamic tails must immediately follow
// the head in order. Never chase arbitrary offsets or decode a tail twice.
func decodeSequence(types []*abiType, count int, data []byte) ([]any, int, error) {
	if count > len(data)/word {
		return nil, 0, ErrInvalidEncoding
	}
	values := make([]any, count)
	type pending struct{ index, offset int }
	var dynamic []pending
	pos := 0
	for i := range count {
		t := types[i%len(types)]
		if t.dynamic {
			if len(data)-pos < word {
				return nil, 0, ErrInvalidEncoding
			}
			dynamic = append(dynamic, pending{i, pos})
			pos += word
			continue
		}
		v, n, err := t.decode(data[pos:])
		if err != nil {
			return nil, 0, err
		}
		values[i] = v
		pos += n
	}
	for _, p := range dynamic {
		if !bytes.Equal(data[p.offset:p.offset+word], numberWord(pos)) {
			return nil, 0, ErrInvalidEncoding
		}
		v, n, err := types[p.index%len(types)].decode(data[pos:])
		if err != nil {
			return nil, 0, err
		}
		values[p.index] = v
		pos += n
	}
	return values, pos, nil
}

func (t *abiType) decode(data []byte) (any, int, error) {
	if len(data) < word {
		return nil, 0, ErrInvalidEncoding
	}
	w := data[:word]
	if t.kind == "array" && t.size != 0 {
		return decodeSequence([]*abiType{t.elem}, t.size, data)
	}
	if t.dynamic {
		// Bound the length in bytes before converting it to int. decodeSequence
		// additionally bounds the element count by the available number of words.
		tail := data[word:]
		size := binary.BigEndian.Uint64(w[24:])
		if !zero(w[:24]) || size > uint64(len(tail)) {
			return nil, 0, ErrInvalidEncoding
		}
		n := int(size)
		if t.kind == "array" {
			v, used, err := decodeSequence([]*abiType{t.elem}, n, tail)
			return v, word + used, err
		}
		padded := (n + word - 1) &^ (word - 1)
		if padded > len(tail) || !zero(tail[n:padded]) {
			return nil, 0, ErrInvalidEncoding
		}
		if t.kind == "string" {
			return string(tail[:n]), word + padded, nil
		}
		return bytes.Clone(tail[:n]), word + padded, nil
	}
	switch t.kind {
	case "address":
		if zero(w[:12]) {
			return tronutils.EncodeCheck(append([]byte{tronutils.TronBytePrefix}, w[12:]...)), word, nil
		}
	case "bool":
		if zero(w[:31]) && w[31] <= 1 {
			return w[31] == 1, word, nil
		}
	case "bytes":
		if zero(w[t.size:]) {
			return bytes.Clone(w[:t.size]), word, nil
		}
	case "uint", "int":
		n := new(big.Int).SetBytes(w)
		if t.kind == "int" && w[0]&0x80 != 0 {
			n.Sub(n, two256)
		}
		if t.fits(n) {
			return n, word, nil
		}
	}
	return nil, 0, ErrInvalidEncoding
}

func zero(data []byte) bool {
	for _, b := range data {
		if b != 0 {
			return false
		}
	}
	return true
}
