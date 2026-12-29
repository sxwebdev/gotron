package abi

import (
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math/big"
	"reflect"
	"strings"

	"github.com/sxwebdev/gotron/pkg/tronutils"
)

// Pack encodes the values in argument order, without the selector.
func (args Arguments) Pack(values ...any) ([]byte, error) {
	if len(values) != len(args) {
		return nil, fmt.Errorf("expected %d arguments, got %d", len(args), len(values))
	}
	types, err := args.types()
	if err != nil {
		return nil, err
	}
	return encodeSequence(types, reflect.ValueOf(values))
}

// A tuple uses one type per value. An array repeats a single element type.
// Write offsets after the entire head is known, including inline fixed arrays.
func encodeSequence(types []*abiType, values reflect.Value) ([]byte, error) {
	head := make([]byte, 0, word*values.Len())
	var tail []byte
	var offsets []int
	for i := range values.Len() {
		t := types[i%len(types)]
		data, err := t.encode(values.Index(i).Interface())
		if err != nil {
			return nil, fmt.Errorf("argument %d: %w", i, err)
		}
		if t.dynamic {
			offsets = append(offsets, len(head))
			head = append(head, numberWord(len(tail))...)
			tail = append(tail, data...)
		} else {
			head = append(head, data...)
		}
	}
	for _, pos := range offsets {
		offset := head[pos+word-8 : pos+word]
		binary.BigEndian.PutUint64(offset, uint64(len(head))+binary.BigEndian.Uint64(offset))
	}
	return append(head, tail...), nil
}

func numberWord(n int) []byte {
	b := make([]byte, word)
	binary.BigEndian.PutUint64(b[word-8:], uint64(n))
	return b
}

func (t *abiType) encode(v any) ([]byte, error) {
	switch t.kind {
	case "array":
		a := reflect.ValueOf(v)
		if a.Kind() != reflect.Slice && a.Kind() != reflect.Array {
			break
		}
		if t.size != 0 && t.size != a.Len() {
			return nil, fmt.Errorf("expected %d elements, got %d", t.size, a.Len())
		}
		data, err := encodeSequence([]*abiType{t.elem}, a)
		if err != nil {
			return nil, err
		}
		if t.size == 0 {
			data = append(numberWord(a.Len()), data...)
		}
		return data, nil
	case "address":
		s, ok := v.(string)
		if !ok {
			break
		}
		addr, err := tronutils.DecodeCheck(s)
		if err != nil {
			return nil, err
		}
		out := make([]byte, word)
		copy(out[12:], addr[1:])
		return out, nil
	case "bool":
		b, ok := v.(bool)
		if !ok {
			break
		}
		if b {
			return numberWord(1), nil
		}
		return numberWord(0), nil
	case "int", "uint":
		return t.integer(v)
	case "string":
		if s, ok := v.(string); ok {
			return dynamicBytes([]byte(s)), nil
		}
	case "bytes":
		var data []byte
		switch x := v.(type) {
		case string:
			var err error
			if strings.HasPrefix(x, "0x") || strings.HasPrefix(x, "0X") {
				data, err = hex.DecodeString(x[2:])
			} else {
				data, err = hex.DecodeString(x)
				if err != nil {
					data, err = base64.StdEncoding.DecodeString(x)
				}
			}
			if err != nil {
				return nil, err
			}
		case []byte:
			data = x
		default:
			a := reflect.ValueOf(v)
			if a.Kind() != reflect.Array || a.Type().Elem() != reflect.TypeFor[byte]() {
				return nil, fmt.Errorf("invalid bytes value %T", v)
			}
			data = make([]byte, a.Len())
			reflect.Copy(reflect.ValueOf(data), a)
		}
		if t.dynamic {
			return dynamicBytes(data), nil
		}
		if len(data) != t.size {
			return nil, fmt.Errorf("expected bytes%d, got %d bytes", t.size, len(data))
		}
		out := make([]byte, word)
		copy(out, data)
		return out, nil
	}
	return nil, fmt.Errorf("invalid %s value %T", t.kind, v)
}

func dynamicBytes(data []byte) []byte {
	out := make([]byte, word+((len(data)+word-1)&^(word-1)))
	binary.BigEndian.PutUint64(out[word-8:], uint64(len(data)))
	copy(out[word:], data)
	return out
}

func (t *abiType) integer(v any) ([]byte, error) {
	var n big.Int
	switch x := v.(type) {
	case string:
		// Bound conversion before handing a JSON string to math/big. Even
		// uint256 fits in 78 decimal digits or 64 hexadecimal digits.
		base := 10
		if strings.HasPrefix(x, "0x") || strings.HasPrefix(x, "0X") {
			base = 16
			x = x[2:]
			if len(x) > 64 || strings.HasPrefix(x, "-") || strings.HasPrefix(x, "+") {
				return nil, fmt.Errorf("invalid hexadecimal integer")
			}
		} else if len(x) > 79 {
			return nil, fmt.Errorf("integer exceeds 256 bits")
		}
		if _, ok := n.SetString(x, base); !ok {
			return nil, fmt.Errorf("invalid integer")
		}
	case *big.Int:
		if x == nil {
			return nil, fmt.Errorf("nil integer")
		}
		n.Set(x)
	default:
		rv := reflect.ValueOf(v)
		switch rv.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			n.SetInt64(rv.Int())
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			n.SetUint64(rv.Uint())
		default:
			return nil, fmt.Errorf("invalid integer %T", v)
		}
	}
	if !t.fits(&n) {
		return nil, fmt.Errorf("integer outside %s%d range", t.kind, t.size)
	}
	if n.Sign() < 0 {
		n.Add(&n, two256)
	}
	return n.FillBytes(make([]byte, word)), nil
}

var two256 = new(big.Int).Lsh(big.NewInt(1), 256)

func (t *abiType) fits(n *big.Int) bool {
	if t.kind == "uint" {
		return n.Sign() >= 0 && n.BitLen() <= t.size
	}
	if n.Sign() < 0 {
		return new(big.Int).Not(n).BitLen() < t.size
	}
	return n.BitLen() < t.size
}
