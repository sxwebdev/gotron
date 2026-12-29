// Package abi encodes Tron contract calls and decodes their results.
package abi

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/sxwebdev/gotron/pkg/tronutils"
	"github.com/sxwebdev/gotron/schema/pb/core"
)

// Param contains one Solidity type and its value.
type Param map[string]any

// Argument describes one input or output in a contract ABI.
type Argument struct {
	Name    string
	Type    string
	Indexed bool
}

// Arguments is an ordered list of Solidity inputs or outputs.
type Arguments []Argument

// Reject numbers before decoding into any can round a uint256 to float64.
// This applies to array elements as well as scalar arguments.
var quotedIntegers = json.WithUnmarshalers(json.UnmarshalFromFunc(func(dec *jsontext.Decoder, _ *any) error {
	if dec.PeekKind() == '0' {
		return errors.New("invalid integer: quote numeric ABI arguments")
	}
	return errors.ErrUnsupported
}))

// LoadFromJSON parses a list of single-key parameters. Integers must be
// decimal strings or 0x-prefixed hexadecimal strings.
func LoadFromJSON(s string) ([]Param, error) {
	if s == "" {
		return nil, nil
	}
	var params []Param
	if err := json.Unmarshal([]byte(s), &params, quotedIntegers); err != nil {
		return nil, err
	}
	return params, nil
}

// Signature returns the four-byte method selector.
func Signature(method string) []byte { return tronutils.Keccak256([]byte(method))[:4] }

// Pack prepends the selector to the encoded arguments.
func Pack(method string, params []Param) ([]byte, error) {
	data, err := GetPaddedParam(params)
	if err != nil {
		return nil, err
	}
	return append(Signature(method), data...), nil
}

// GetPaddedParam encodes arguments without a selector, e.g. for a constructor.
func GetPaddedParam(params []Param) ([]byte, error) {
	args := make(Arguments, len(params))
	values := make([]any, len(params))
	for i, p := range params {
		if len(p) != 1 {
			return nil, fmt.Errorf("argument %d must contain one type", i)
		}
		for name, v := range p {
			args[i].Type = name
			values[i] = v
		}
	}
	return args.Pack(values...)
}

// GetParser returns a method's output arguments.
func GetParser(contract *core.SmartContract_ABI, method string) (Arguments, error) {
	return parser(contract, method, (*core.SmartContract_ABI_Entry).GetOutputs)
}

// GetInputsParser returns a method's input arguments.
func GetInputsParser(contract *core.SmartContract_ABI, method string) (Arguments, error) {
	return parser(contract, method, (*core.SmartContract_ABI_Entry).GetInputs)
}

func parser(contract *core.SmartContract_ABI, method string, selectParams func(*core.SmartContract_ABI_Entry) []*core.SmartContract_ABI_Entry_Param) (Arguments, error) {
	for _, entry := range contract.GetEntrys() {
		if entry == nil || entry.Name != method {
			continue
		}
		var args Arguments
		for _, p := range selectParams(entry) {
			args = append(args, Argument{Name: p.GetName(), Type: p.GetType(), Indexed: p.GetIndexed()})
		}
		if _, err := args.types(); err != nil {
			return nil, err
		}
		return args, nil
	}
	return nil, errors.New("not found")
}

const word = 32

// Arrays wrap their element type. A zero array size means a length-prefixed
// array. A fixed array of dynamic elements is itself dynamic.
type abiType struct {
	kind    string
	size    int
	elem    *abiType
	dynamic bool
}

// NonIndexed returns the arguments present in event data, excluding topics.
func (args Arguments) NonIndexed() Arguments {
	for i, arg := range args {
		if arg.Indexed {
			result := make(Arguments, i, len(args)-1)
			copy(result, args[:i])
			for _, other := range args[i+1:] {
				if !other.Indexed {
					result = append(result, other)
				}
			}
			return result
		}
	}
	return args
}

func (args Arguments) types() ([]*abiType, error) {
	types := make([]*abiType, len(args))
	for i, arg := range args {
		t := parseType(arg.Type)
		if t == nil {
			return nil, fmt.Errorf("unsupported ABI type %q", arg.Type)
		}
		types[i] = t
	}
	return types, nil
}

func parseType(name string) *abiType {
	base, _, _ := strings.Cut(name, "[")
	rest := name[len(base):]
	t := &abiType{kind: base}
	switch base {
	case "address", "bool":
	case "bytes", "string":
		t.dynamic = true
	default:
		kind := strings.TrimRight(base, "0123456789")
		n, err := strconv.Atoi(base[len(kind):])
		if err != nil || n < 1 || base[len(kind)] == '0' {
			return nil
		}
		switch kind {
		case "uint", "int":
			if n > 256 || n%8 != 0 {
				return nil
			}
		case "bytes":
			if n > word {
				return nil
			}
		default:
			return nil
		}
		t.kind, t.size = kind, n
	}
	// Bound recursion even when the type comes from an untrusted contract.
	for depth := 0; rest != ""; depth++ {
		if depth >= 16 || rest[0] != '[' {
			return nil
		}
		dim, tail, ok := strings.Cut(rest[1:], "]")
		if !ok {
			return nil
		}
		n := 0
		if dim != "" {
			var err error
			n, err = strconv.Atoi(dim)
			if err != nil || n <= 0 || dim[0] < '1' || dim[0] > '9' {
				return nil
			}
		}
		t = &abiType{kind: "array", elem: t, size: n, dynamic: n == 0 || t.dynamic}
		rest = tail
	}
	return t
}
