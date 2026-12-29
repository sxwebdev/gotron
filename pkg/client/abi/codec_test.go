package abi_test

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/sxwebdev/gotron/pkg/client/abi"
)

// The array head starts after its length. Its two offsets are relative to
// that head, while the outer offset skips both inline uint16s and itself.
func TestNestedABIEncoding(t *testing.T) {
	args := abi.Arguments{{Type: "uint16[2]"}, {Type: "string[]"}}
	data, err := args.Pack([2]uint16{1, 2}, []string{"a", "bc"})
	require.NoError(t, err)
	expected := fmt.Sprintf("%064x%064x%064x%064x%064x%064x%064x%s%064x%s", 1, 2, 96, 2, 64, 128, 1, "61"+strings.Repeat("0", 62), 2, "6263"+strings.Repeat("0", 60))
	require.Equal(t, expected, hex.EncodeToString(data))
	values, err := args.Unpack(data)
	require.NoError(t, err)
	require.Equal(t, []any{[]any{big.NewInt(1), big.NewInt(2)}, []any{"a", "bc"}}, values)
}

func TestContractParsers(t *testing.T) {
	contract, err := abi.LoadContractABI(`[{"type":"function","name":"f","inputs":[{"type":"address","name":"who"}],"outputs":[{"type":"bool"},{"type":"bytes2"},{"type":"int24"},{"type":"bytes"}]}]`)
	require.NoError(t, err)
	in, err := abi.GetInputsParser(contract, "f")
	require.NoError(t, err)
	require.Equal(t, abi.Arguments{{Name: "who", Type: "address"}}, in)
	addr, err := in.Unpack(make([]byte, 32))
	require.NoError(t, err)
	require.Equal(t, []any{"T9yD14Nj9j7xAB4dbGeiX9h8unkKHxuWwb"}, addr)
	out, err := abi.GetParser(contract, "f")
	require.NoError(t, err)
	data, err := out.Pack(true, [2]byte{1, 2}, -8388608, "deadbeef")
	require.NoError(t, err)
	require.Equal(t, strings.Repeat("ff", 29)+"800000", hex.EncodeToString(data[64:96]))
	got, err := out.Unpack(data)
	require.NoError(t, err)
	require.Equal(t, []any{true, []byte{1, 2}, big.NewInt(-8388608), []byte{0xde, 0xad, 0xbe, 0xef}}, got)
}

func TestIntegerBounds(t *testing.T) {
	for bits := 8; bits <= 256; bits += 8 {
		for _, kind := range []string{"int", "uint"} {
			name := fmt.Sprintf("%s%d", kind, bits)
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				args := abi.Arguments{{Type: name}}
				min := new(big.Int)
				width := bits
				if kind == "int" {
					width--
					min.Neg(new(big.Int).Lsh(big.NewInt(1), uint(width)))
				}
				limit := new(big.Int).Lsh(big.NewInt(1), uint(width))
				for _, n := range []*big.Int{min, new(big.Int).Sub(limit, big.NewInt(1))} {
					data, err := args.Pack(n.String())
					require.NoError(t, err)
					got, err := args.Unpack(data)
					require.NoError(t, err)
					require.Equal(t, 0, n.Cmp(got[0].(*big.Int)))
				}
				for _, n := range []*big.Int{new(big.Int).Sub(min, big.NewInt(1)), limit} {
					_, err := args.Pack(n)
					require.Error(t, err)
				}
			})
		}
	}
}

func TestRejectMalformedABI(t *testing.T) {
	for _, name := range []string{"uint0", "uint7", "uint264", "bytes33", "uint8[0]", "bool[", "int8[2]x", "uint8[+1]", "bool" + strings.Repeat("[]", 17)} {
		_, err := (abi.Arguments{{Type: name}}).Unpack(nil)
		require.Error(t, err, name)
	}
	for _, p := range []abi.Param{{"uint256": 1.0}, {"int8": nil}, {"bool": "false"}, {"uint16[2]": []int{1}}, {"uint8[]": []any{nil}}} {
		_, err := abi.GetPaddedParam([]abi.Param{p})
		require.Error(t, err)
	}
	for _, tc := range []struct {
		name, typ string
		data      []byte
	}{
		{"short", "uint8", make([]byte, 31)},
		{"trailing", "bool", make([]byte, 64)},
		{"invalid bool", "bool", append(make([]byte, 31), 2)},
		{"bad sign extension", "int8", append(make([]byte, 31), 255)},
		{"address padding", "address", bytes.Repeat([]byte{1}, 32)},
		{"bytes padding", "bytes4", bytes.Repeat([]byte{1}, 32)},
		{"offset into head", "string", make([]byte, 64)},
		{"missing array", "string[2]", append(make([]byte, 31), 32)},
		{"oversized array", "uint8[999999999]", make([]byte, 32)},
		{"oversized length", "bytes[]", append(append(make([]byte, 31), 32), bytes.Repeat([]byte{255}, 32)...)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := (abi.Arguments{{Type: tc.typ}}).Unpack(tc.data)
			require.ErrorIs(t, err, abi.ErrInvalidEncoding)
		})
	}
}

func FuzzABI(f *testing.F) {
	for _, tc := range []struct {
		typ   string
		value any
	}{
		{"string[][2]", [2][]string{{"a", "b"}, {""}}},
		{"uint256[]", []string{"1", "2"}},
		{"bytes", []byte{1, 2, 3}},
		{"address", "TEvHMZWyfjCAdDJEKYxYVL8rRpigddLC1R"},
	} {
		data, err := (abi.Arguments{{Type: tc.typ}}).Pack(tc.value)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(tc.typ, data)
	}
	f.Fuzz(func(t *testing.T, typ string, data []byte) {
		args := abi.Arguments{{Type: typ}}
		values, err := args.Unpack(data)
		if err != nil {
			return
		}
		encoded, err := args.Pack(values...)
		require.NoError(t, err)
		require.Equal(t, data, encoded)
	})
}

func TestEventDataExcludesTopics(t *testing.T) {
	contract, err := abi.LoadContractABI(solcOutput)
	require.NoError(t, err)
	args, err := abi.GetInputsParser(contract, "Transfer")
	require.NoError(t, err)
	require.Len(t, args, 3)
	values, err := args.Unpack(big.NewInt(123).FillBytes(make([]byte, 32)))
	require.NoError(t, err)
	require.Equal(t, []any{big.NewInt(123)}, values)
	values, err = args[:2].Unpack(nil)
	require.NoError(t, err)
	require.Empty(t, values)
}

func TestExplicitHex(t *testing.T) {
	args := abi.Arguments{{Type: "bytes"}}
	for _, s := range []string{"0x12", "0X12"} {
		encoded, err := args.Pack(s)
		require.NoError(t, err)
		got, err := args.Unpack(encoded)
		require.NoError(t, err)
		require.Equal(t, []any{[]byte{0x12}}, got)
	}
	for _, s := range []string{"0xgg", "0x1"} {
		_, err := args.Pack(s)
		require.Error(t, err)
	}
}

func TestInvalidIntegerRepresentations(t *testing.T) {
	for _, s := range []string{"0x-1", "0x+1", strings.Repeat("1", 1024) + "!"} {
		_, err := (abi.Arguments{{Type: "int256"}}).Pack(s)
		require.Error(t, err)
		require.Less(t, len(err.Error()), 128)
	}
}
