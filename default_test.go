package go_default

import (
	"errors"
	"github.com/stretchr/testify/require"
	"math/big"
	"net"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"
)

type Foo struct {
	String string `default:"hello"`

	Int           int `default:"1"`
	IntWithoutTag int

	Uint uint `default:"123"`

	Float32 float32 `default:"2.0"`
	Float64 float64 `default:"1.0"`

	Bool bool `default:"true"`

	// Complex types

	Duration       time.Duration `default:"1s"`
	Time           time.Time     `default:"2025-01-10T17:20:00Z"`                                        // use time.RFC3339 as default layout
	TimeWithLayout time.Time     `default:"Fri, 10 Jan 2025 17:20:00 UTC;Mon, 02 Jan 2006 15:04:05 MST"` // use custom layout time.RFC1123
	URL            *url.URL      `default:"https://example.com"`
	IPV4           *net.IPAddr   `default:"156.33.241.5"`
	IPV6           *net.IPAddr   `default:"2600:1400:a::1743:fa93"`
	HexBytes       []byte        `default:"0x1234"`
	Base64Bytes    []byte        `default:"SGVsbG8="`

	// Type implemented encoding.TextUnmarshaler
	BigInt    big.Int    `default:"1234567890"`
	BigIntPtr *big.Int   `default:"1234567890987654321"`
	BigFloat  *big.Float `default:"1.234"`

	Nested       Nested `default:"dive"` // Use dive to indicate dive into the nested struct
	NestedIgnore Nested // not add default tag will be ignored

	NestedPtr *Nested `default:"dive"`

	Anonymous     `default:"dive"`
	*AnonymousPtr `default:"dive"`
}

type Nested struct {
	String string `default:"world"`
}

type Anonymous = Nested
type AnonymousPtr = Nested

func TestStruct(t *testing.T) {
	foo := &Foo{}

	err := Struct(foo)
	require.NoError(t, err)

	require.EqualValues(t, "hello", foo.String)
	require.EqualValues(t, 1, foo.Int)
	require.EqualValues(t, 0, foo.IntWithoutTag)
	require.EqualValues(t, 123, foo.Uint)
	require.EqualValues(t, 2.0, foo.Float32)
	require.EqualValues(t, 1.0, foo.Float64)
	require.EqualValues(t, true, foo.Bool)
	require.EqualValues(t, time.Second, foo.Duration)
	require.EqualValues(t, time.Date(2025, 1, 10, 17, 20, 0, 0, time.UTC), foo.Time)
	require.EqualValues(t, time.Date(2025, 1, 10, 17, 20, 0, 0, time.UTC), foo.TimeWithLayout)
	require.EqualValues(t, "https://example.com", foo.URL.String())
	require.EqualValues(t, "156.33.241.5", foo.IPV4.String())
	require.EqualValues(t, "2600:1400:a::1743:fa93", foo.IPV6.String())
	require.EqualValues(t, []byte{0x12, 0x34}, foo.HexBytes)
	require.EqualValues(t, []byte("Hello"), foo.Base64Bytes)
	require.EqualValues(t, "1234567890", foo.BigInt.String())
	require.EqualValues(t, "1234567890987654321", foo.BigIntPtr.String())
	require.EqualValues(t, "1.234", foo.BigFloat.String())
	require.EqualValues(t, "world", foo.Nested.String)
	require.EqualValues(t, "", foo.NestedIgnore.String)
	require.EqualValues(t, "world", foo.NestedPtr.String)
	require.EqualValues(t, "world", foo.Anonymous.String)
	require.EqualValues(t, "world", foo.AnonymousPtr.String)

	foo = &Foo{
		Time: time.Now(),
	}
	err = Struct(foo)
	require.NoError(t, err)
	require.NotEqualValues(t, time.Date(2025, 1, 10, 17, 20, 0, 0, time.UTC), foo.Time)
}

func TestStruct_String(t *testing.T) {
	t.Run("set", func(t *testing.T) {
		foo := &Foo{}
		err := Struct(foo)
		require.NoError(t, err)
		require.EqualValues(t, "hello", foo.String)
	})
	t.Run("not set", func(t *testing.T) {
		foo := &Foo{
			String: "world",
		}
		err := Struct(foo)
		require.NoError(t, err)
	})
}

func TestStruct_Int(t *testing.T) {
	t.Run("set", func(t *testing.T) {
		foo := &Foo{}
		err := Struct(foo)
		require.NoError(t, err)
		require.EqualValues(t, 1, foo.Int)
	})
	t.Run("not set", func(t *testing.T) {
		foo := &Foo{
			Int: 2,
		}
		err := Struct(foo)
		require.NoError(t, err)
		require.EqualValues(t, 2, foo.Int)
	})
	t.Run("should return error when failed to parse int", func(t *testing.T) {
		var foo struct {
			Int int `default:"not int"`
		}
		err := Struct(&foo)
		require.ErrorContains(t, err, "cannot set default value for Int, parse not int to int failed")
	})
}

func TestStruct_IntPtr(t *testing.T) {
	t.Run("set", func(t *testing.T) {
		var foo struct {
			ValuePtr *int `default:"1"`
		}
		err := Struct(&foo)
		require.NoError(t, err)
		require.EqualValues(t, 1, *foo.ValuePtr)
	})
	t.Run("not set", func(t *testing.T) {
		var foo struct {
			ValuePtr *int `default:"1"`
		}
		var i = 10
		foo.ValuePtr = &i
		err := Struct(&foo)
		require.NoError(t, err)
		require.EqualValues(t, 10, *foo.ValuePtr)
	})
}

func TestStruct_Uint(t *testing.T) {
	t.Run("set", func(t *testing.T) {
		foo := &Foo{}
		err := Struct(foo)
		require.NoError(t, err)
		require.EqualValues(t, 123, foo.Uint)
	})
	t.Run("not set", func(t *testing.T) {
		foo := &Foo{
			Uint: 456,
		}
		err := Struct(foo)
		require.NoError(t, err)
		require.EqualValues(t, 456, foo.Uint)
	})
}

func TestStruct_UintPtr(t *testing.T) {
	t.Run("set", func(t *testing.T) {
		var foo struct {
			ValuePtr *uint `default:"1"`
		}
		err := Struct(&foo)
		require.NoError(t, err)
		require.EqualValues(t, 1, *foo.ValuePtr)
	})
	t.Run("not set", func(t *testing.T) {
		var foo struct {
			ValuePtr *uint `default:"1"`
		}
		var i uint = 10
		foo.ValuePtr = &i
		err := Struct(&foo)
		require.NoError(t, err)
		require.EqualValues(t, 10, *foo.ValuePtr)
	})
}

func TestStruct_Float32(t *testing.T) {
	t.Run("set", func(t *testing.T) {
		foo := &Foo{}
		err := Struct(foo)
		require.NoError(t, err)
		require.EqualValues(t, 2.0, foo.Float32)
	})
	t.Run("not set", func(t *testing.T) {
		foo := &Foo{
			Float32: 3.0,
		}
		err := Struct(foo)
		require.NoError(t, err)
		require.EqualValues(t, 3.0, foo.Float32)
	})
}

func TestStruct_Float64(t *testing.T) {
	t.Run("set", func(t *testing.T) {
		foo := &Foo{}
		err := Struct(foo)
		require.NoError(t, err)
		require.EqualValues(t, 1.0, foo.Float64)
	})
	t.Run("not set", func(t *testing.T) {
		foo := &Foo{
			Float64: 4.0,
		}
		err := Struct(foo)
		require.NoError(t, err)
		require.EqualValues(t, 4.0, foo.Float64)
	})
}

func TestStruct_Float64Ptr(t *testing.T) {
	t.Run("set", func(t *testing.T) {
		var foo struct {
			ValuePtr *float64 `default:"1.432"`
		}
		err := Struct(&foo)
		require.NoError(t, err)
		require.EqualValues(t, 1.432, *foo.ValuePtr)
	})
	t.Run("not set", func(t *testing.T) {
		var foo struct {
			ValuePtr *float64 `default:"1"`
		}
		var i = 1.234
		foo.ValuePtr = &i
		err := Struct(&foo)
		require.NoError(t, err)
		require.EqualValues(t, 1.234, *foo.ValuePtr)
	})
}

func TestStruct_Bool(t *testing.T) {
	t.Run("set", func(t *testing.T) {
		var boolT struct {
			Bool bool `default:"false"`
		}
		err := Struct(&boolT)
		require.NoError(t, err)
		require.EqualValues(t, false, boolT.Bool)
	})
	t.Run("not set", func(t *testing.T) {
		var boolT struct {
			Bool bool `default:"false"`
		}
		boolT.Bool = true
		err := Struct(&boolT)
		require.NoError(t, err)
		require.EqualValues(t, true, boolT.Bool)
	})
}

func TestStruct_Duration(t *testing.T) {
	t.Run("set", func(t *testing.T) {
		foo := &Foo{}
		err := Struct(foo)
		require.NoError(t, err)
		require.EqualValues(t, time.Second, foo.Duration)
	})
	t.Run("not set", func(t *testing.T) {
		foo := &Foo{
			Duration: 2 * time.Second,
		}
		err := Struct(foo)
		require.NoError(t, err)
		require.EqualValues(t, 2*time.Second, foo.Duration)
	})
}

func TestStruct_DurationPtr(t *testing.T) {
	t.Run("set", func(t *testing.T) {
		var foo struct {
			ValuePtr *time.Duration `default:"1s"`
		}
		err := Struct(&foo)
		require.NoError(t, err)
		require.EqualValues(t, time.Second, *foo.ValuePtr)
	})
	t.Run("not set", func(t *testing.T) {
		var foo struct {
			ValuePtr *time.Duration `default:"1"`
		}
		var i = time.Hour
		foo.ValuePtr = &i
		err := Struct(&foo)
		require.NoError(t, err)
		require.EqualValues(t, time.Hour, *foo.ValuePtr)
	})
}

func TestStruct_Time(t *testing.T) {
	t.Run("set", func(t *testing.T) {
		foo := &Foo{}
		err := Struct(foo)
		require.NoError(t, err)
		require.EqualValues(t, time.Date(2025, 1, 10, 17, 20, 0, 0, time.UTC), foo.Time)
	})
	t.Run("not set", func(t *testing.T) {
		foo := &Foo{
			Time: time.Now(),
		}
		err := Struct(foo)
		require.NoError(t, err)
		require.NotEqualValues(t, time.Date(2025, 1, 10, 17, 20, 0, 0, time.UTC), foo.Time)
	})
}

func TestStruct_TimePtr(t *testing.T) {
	t.Run("set", func(t *testing.T) {
		var foo struct {
			ValuePtr *time.Time `default:"2025-01-10T17:20:00Z"`
		}
		err := Struct(&foo)
		require.NoError(t, err)
		require.EqualValues(t, time.Date(2025, 1, 10, 17, 20, 0, 0, time.UTC), *foo.ValuePtr)
	})
	t.Run("not set", func(t *testing.T) {
		var foo struct {
			ValuePtr *time.Time `default:"2025-01-10T17:20:00Z"`
		}
		var i = time.Now()
		foo.ValuePtr = &i
		err := Struct(&foo)
		require.NoError(t, err)
		require.EqualValues(t, i, *foo.ValuePtr)
	})
}

func TestStruct_TimeWithLayout(t *testing.T) {
	t.Run("set", func(t *testing.T) {
		foo := &Foo{}
		err := Struct(foo)
		require.NoError(t, err)
		require.EqualValues(t, time.Date(2025, 1, 10, 17, 20, 0, 0, time.UTC), foo.TimeWithLayout)
	})
	t.Run("not set", func(t *testing.T) {
		foo := &Foo{
			TimeWithLayout: time.Now(),
		}
		err := Struct(foo)
		require.NoError(t, err)
		require.NotEqualValues(t, time.Date(2025, 1, 10, 17, 20, 0, 0, time.UTC), foo.TimeWithLayout)
	})
}

func TestStruct_URL(t *testing.T) {
	t.Run("set", func(t *testing.T) {
		foo := &Foo{}
		err := Struct(foo)
		require.NoError(t, err)
		require.EqualValues(t, "https://example.com", foo.URL.String())
	})
	t.Run("not set", func(t *testing.T) {
		foo := &Foo{
			URL: &url.URL{Scheme: "https", Host: "github.com"},
		}
		err := Struct(foo)
		require.NoError(t, err)
		require.EqualValues(t, "https://github.com", foo.URL.String())
	})
}

func TestStruct_IPAddr(t *testing.T) {
	t.Run("set", func(t *testing.T) {
		foo := &Foo{}
		err := Struct(foo)
		require.NoError(t, err)
		require.EqualValues(t, "2600:1400:a::1743:fa93", foo.IPV6.String())
	})
	t.Run("not set", func(t *testing.T) {
		foo := &Foo{}
		foo.IPV6 = &net.IPAddr{IP: net.ParseIP("2600:1400:a::1743:fa78")}
		err := Struct(foo)
		require.NoError(t, err)
		require.EqualValues(t, "2600:1400:a::1743:fa78", foo.IPV6.String())
	})
}

func TestStruct_HexBytes(t *testing.T) {
	t.Run("set", func(t *testing.T) {
		foo := &Foo{}
		err := Struct(foo)
		require.NoError(t, err)
		require.EqualValues(t, []byte{0x12, 0x34}, foo.HexBytes)
	})
	t.Run("not set", func(t *testing.T) {
		foo := &Foo{
			HexBytes: []byte{0x56, 0x78},
		}
		err := Struct(foo)
		require.NoError(t, err)
		require.EqualValues(t, []byte{0x56, 0x78}, foo.HexBytes)
	})
}

func TestStruct_Base64Bytes(t *testing.T) {
	t.Run("set", func(t *testing.T) {
		foo := &Foo{}
		err := Struct(foo)
		require.NoError(t, err)
		require.EqualValues(t, []byte("Hello"), foo.Base64Bytes)
	})
	t.Run("not set", func(t *testing.T) {
		foo := &Foo{
			Base64Bytes: []byte("World"),
		}
		err := Struct(foo)
		require.NoError(t, err)
		require.EqualValues(t, []byte("World"), foo.Base64Bytes)
	})
}

func TestStruct_BigIntPtr(t *testing.T) {
	t.Run("set", func(t *testing.T) {
		foo := &Foo{}
		err := Struct(foo)
		require.NoError(t, err)
		require.EqualValues(t, "1234567890987654321", foo.BigIntPtr.String())
	})
	t.Run("not set", func(t *testing.T) {
		foo := &Foo{
			BigIntPtr: big.NewInt(9876543210),
		}
		err := Struct(foo)
		require.NoError(t, err)
		require.EqualValues(t, "9876543210", foo.BigIntPtr.String())
	})
}

func TestStruct_BigFloat(t *testing.T) {
	t.Run("set", func(t *testing.T) {
		foo := &Foo{}
		err := Struct(foo)
		require.NoError(t, err)
		require.EqualValues(t, "1.234", foo.BigFloat.String())
	})
	t.Run("not set", func(t *testing.T) {
		foo := &Foo{
			BigFloat: big.NewFloat(5.678),
		}
		err := Struct(foo)
		require.NoError(t, err)
		require.EqualValues(t, "5.678", foo.BigFloat.String())
	})
}

func TestStruct_Nested(t *testing.T) {
	t.Run("set", func(t *testing.T) {
		foo := &Foo{}
		err := Struct(foo)
		require.NoError(t, err)
		require.EqualValues(t, "world", foo.Nested.String)
	})
	t.Run("not set", func(t *testing.T) {
		foo := &Foo{
			Nested: Nested{String: "universe"},
		}
		err := Struct(foo)
		require.NoError(t, err)
		require.EqualValues(t, "universe", foo.Nested.String)
	})
}

func TestStruct_NestedPtr(t *testing.T) {
	t.Run("set", func(t *testing.T) {
		foo := &Foo{}
		err := Struct(foo)
		require.NoError(t, err)
		require.EqualValues(t, "world", foo.NestedPtr.String)
	})
	t.Run("not set", func(t *testing.T) {
		foo := &Foo{
			NestedPtr: &Nested{String: "galaxy"},
		}
		err := Struct(foo)
		require.NoError(t, err)
		require.EqualValues(t, "galaxy", foo.NestedPtr.String)
	})
}

func TestStruct_Anonymous(t *testing.T) {
	t.Run("set", func(t *testing.T) {
		foo := &Foo{}
		err := Struct(foo)
		require.NoError(t, err)
		require.EqualValues(t, "world", foo.Anonymous.String)
	})
	t.Run("not set", func(t *testing.T) {
		foo := &Foo{
			Anonymous: Nested{String: "cosmos"},
		}
		err := Struct(foo)
		require.NoError(t, err)
		require.EqualValues(t, "cosmos", foo.Anonymous.String)
	})
}

func TestStruct_AnonymousPtr(t *testing.T) {
	t.Run("set", func(t *testing.T) {
		foo := &Foo{}
		err := Struct(foo)
		require.NoError(t, err)
		require.EqualValues(t, "world", foo.AnonymousPtr.String)
	})
	t.Run("not set", func(t *testing.T) {
		foo := &Foo{
			AnonymousPtr: &Nested{String: "multiverse"},
		}
		err := Struct(foo)
		require.NoError(t, err)
		require.EqualValues(t, "multiverse", foo.AnonymousPtr.String)
	})
}

func TestStruct_CustomStringSetter(t *testing.T) {
	var foo struct {
		String string `defaults:"hello"`
	}
	err := Struct(&foo,
		WithTagName("defaults"),
		WithSetters(append(
			DefaultSetters(),
			func(path string, fieldValue reflect.Value, value string) (set bool, err error) {
				if fieldValue.Type().Kind() != reflect.String {
					return false, nil
				}
				fieldValue.SetString(value + " world")
				return true, nil
			},
		)...,
		),
	)
	require.NoError(t, err)
	require.EqualValues(t, "hello world", foo.String)
}

func TestStruct_UnsupportedType(t *testing.T) {
	var foo struct {
		Unsupported chan int `default:"1"`
	}
	err := Struct(&foo)
	require.ErrorContains(t, err, "cannot set default value for Unsupported, no suitable default setter for chan int")
}

func TestStruct_NumberOverflow(t *testing.T) {
	for _, input := range []any{
		&struct {
			Signed int8 `default:"128"`
		}{},
		&struct {
			Unsigned uint8 `default:"256"`
		}{},
		&struct {
			Float float32 `default:"1e39"`
		}{},
	} {
		require.Error(t, Struct(input))
		require.True(t, reflect.ValueOf(input).Elem().IsZero())
	}
}

func TestStruct_InvalidInput(t *testing.T) {
	for _, input := range []any{nil, (*Foo)(nil), Foo{}, new(int)} {
		require.ErrorIs(t, Struct(input), ErrNotPointer)
	}
}

func TestStruct_UnexportedEmbeddedStruct(t *testing.T) {
	type embedded struct {
		Value string `default:"filled"`
	}
	t.Run("value", func(t *testing.T) {
		var cfg struct {
			embedded `default:"dive"`
		}
		require.NoError(t, Struct(&cfg))
		require.Equal(t, "filled", cfg.Value)
	})
	t.Run("existing pointer", func(t *testing.T) {
		cfg := struct {
			*embedded `default:"dive"`
		}{&embedded{}}
		require.NoError(t, Struct(&cfg))
		require.Equal(t, "filled", cfg.Value)
	})
	t.Run("nil pointer", func(t *testing.T) {
		var cfg struct {
			*embedded `default:"dive"`
		}
		require.ErrorContains(t, Struct(&cfg), "embedded")
		require.Nil(t, cfg.embedded)
	})
}

func TestStruct_UnexportedField(t *testing.T) {
	var cfg struct {
		Nested struct {
			private int `default:"1"`
		} `default:"dive"`
	}
	require.ErrorContains(t, Struct(&cfg), "Nested.private")
}

func TestStruct_TextUnmarshalRetry(t *testing.T) {
	var cfg struct {
		Value *big.Int `default:"invalid"`
	}
	require.Error(t, Struct(&cfg))
	require.Nil(t, cfg.Value)
	require.Error(t, Struct(&cfg))
	require.Nil(t, cfg.Value)
}

func TestStruct_RecursivePointers(t *testing.T) {
	type Node struct {
		Next *Node  `default:"dive"`
		Name string `default:"filled"`
	}
	// Fail safely if a regression makes the walker descend past the test fixtures.
	limitDepth := WithSetters(append(DefaultSetters(), func(path string, _ reflect.Value, _ string) (bool, error) {
		if strings.Count(path, ".") > 4 {
			return false, errors.New("unexpected recursion depth at " + path)
		}
		return false, nil
	})...)

	t.Run("finite chain", func(t *testing.T) {
		tail := &Node{}
		head := &Node{Next: tail}
		require.NoError(t, Struct(head, limitDepth))
		require.Same(t, tail, head.Next)
		require.Nil(t, tail.Next)
		require.Equal(t, "filled", head.Name)
		require.Equal(t, "filled", tail.Name)
	})

	t.Run("existing cycle", func(t *testing.T) {
		head := &Node{}
		tail := &Node{Next: head}
		head.Next = tail
		require.NoError(t, Struct(head, limitDepth))
		require.Same(t, tail, head.Next)
		require.Same(t, head, tail.Next)
		require.Equal(t, "filled", head.Name)
		require.Equal(t, "filled", tail.Name)
	})

	t.Run("indirect recursion in sibling branches", func(t *testing.T) {
		type Parent struct {
			Child *struct {
				Parent *Parent `default:"dive"`
				Name   string  `default:"filled"`
			} `default:"dive"`
		}
		var root struct {
			Left  *Parent `default:"dive"`
			Right *Parent `default:"dive"`
		}
		require.NoError(t, Struct(&root, limitDepth))
		for _, parent := range []*Parent{root.Left, root.Right} {
			require.NotNil(t, parent)
			require.NotNil(t, parent.Child)
			require.Nil(t, parent.Child.Parent)
			require.Equal(t, "filled", parent.Child.Name)
		}
	})
}

func TestScalarPointerPresence(t *testing.T) {
	type config struct {
		Flag    *bool   `default:"true"`
		Port    *int    `default:"8080"`
		Name    *string `default:""`
		Missing *string
	}
	cfg := config{Flag: new(bool), Port: new(int)}
	require.NoError(t, Struct(&cfg, WithNilOnlyScalarPointers()))
	require.False(t, *cfg.Flag)
	require.Zero(t, *cfg.Port)
	require.NotNil(t, cfg.Name)
	require.Empty(t, *cfg.Name)
	require.Nil(t, cfg.Missing)
	require.NoError(t, Struct(&cfg))
	require.True(t, *cfg.Flag)
	require.Equal(t, 8080, *cfg.Port)
	var fresh config
	require.NoError(t, Struct(&fresh, WithNilOnlyScalarPointers()))
	require.True(t, *fresh.Flag)
	require.Equal(t, 8080, *fresh.Port)
}

func TestTextValueAndPointerTimeLayout(t *testing.T) {
	var cfg struct {
		Start  *time.Time `default:"2025-01-10;2006-01-02"`
		Number big.Int    `default:"123"`
	}
	require.NoError(t, Struct(&cfg))
	require.Equal(t, "2025-01-10", cfg.Start.Format("2006-01-02"))
	require.Equal(t, "123", cfg.Number.String())
	cfg.Number.SetInt64(456)
	start := cfg.Start
	require.NoError(t, Struct(&cfg))
	require.Same(t, start, cfg.Start)
	require.Equal(t, "456", cfg.Number.String())

	var bad struct {
		Number big.Int `default:"bad"`
	}
	require.ErrorContains(t, Struct(&bad), "Number")
	require.True(t, reflect.ValueOf(bad.Number).IsZero())
	var badTime struct {
		Start *time.Time `default:"bad;2006-01-02"`
	}
	require.ErrorContains(t, Struct(&badTime), "Start")
	require.Nil(t, badTime.Start)
}

func TestCollectionDefaults(t *testing.T) {
	type config struct {
		Ports  []int             `default:"[80,443]"`
		Labels map[string]string `default:"{\"env\":\"dev\"}"`
	}
	var cfg config
	require.NoError(t, Struct(&cfg))
	require.Equal(t, []int{80, 443}, cfg.Ports)
	require.Equal(t, map[string]string{"env": "dev"}, cfg.Labels)
	cfg = config{Ports: []int{}, Labels: map[string]string{}}
	require.NoError(t, Struct(&cfg))
	require.Equal(t, []int{}, cfg.Ports)
	require.Equal(t, map[string]string{}, cfg.Labels)
	var bad struct {
		Ports *[]int `default:"[80,false]"`
	}
	require.ErrorContains(t, Struct(&bad), "Ports")
	require.Nil(t, bad.Ports)
}

func TestCollectionDive(t *testing.T) {
	type server struct {
		Port  int               `defaults:"8080"`
		Peers map[string]server `defaults:"dive"`
	}
	peers := map[string]server{}
	peers["self"] = server{Peers: peers}
	type cfgType struct {
		List  []server           `defaults:"dive"`
		Refs  []*server          `defaults:"dive"`
		Peers map[string]server  `defaults:"dive"`
		Named map[string]*server `defaults:"dive"`
	}
	cfg := cfgType{List: []server{{}, {Port: 1234}}, Refs: []*server{nil, {}}, Peers: peers, Named: map[string]*server{"nil": nil, "node": {}}}
	// Bound this cyclic fixture so a regression reports a normal test failure.
	guard := func(path string, _ reflect.Value, _ string) (bool, error) {
		if strings.Count(path, ".") > 6 {
			return false, errors.New("unexpected recursion at " + path)
		}
		return false, nil
	}
	require.NoError(t, Struct(&cfg, WithTagName("defaults"), WithSetters(append(DefaultSetters(), guard)...)))
	require.Equal(t, 8080, cfg.List[0].Port)
	require.Equal(t, 1234, cfg.List[1].Port)
	require.Nil(t, cfg.Refs[0])
	require.Equal(t, 8080, cfg.Refs[1].Port)
	require.Equal(t, 8080, cfg.Peers["self"].Port)
	require.Nil(t, cfg.Named["nil"])
	require.Equal(t, 8080, cfg.Named["node"].Port)
	var empty cfgType
	require.NoError(t, Struct(&empty, WithTagName("defaults")))
	require.Nil(t, empty.List)
	require.Nil(t, empty.Peers)
}

func TestCollectionDiveErrorPaths(t *testing.T) {
	type server struct {
		Port int `default:"invalid"`
	}
	list := struct {
		Servers []server `default:"dive"`
	}{[]server{{}}}
	require.ErrorContains(t, Struct(&list), "Servers[0].Port")
	index := struct {
		Servers map[string]server `default:"dive"`
	}{map[string]server{"api": {}}}
	require.ErrorContains(t, Struct(&index), "Servers[api].Port")
	invalid := struct {
		Ports []int `default:"dive"`
	}{[]int{80}}
	require.ErrorContains(t, Struct(&invalid), "Ports")
}

func TestDiveWithPromotedTextDecoder(t *testing.T) {
	type nested struct {
		*big.Int
		Port int `default:"8080"`
	}
	var cfg struct {
		Nested nested `default:"dive"`
	}
	require.NoError(t, Struct(&cfg))
	require.Nil(t, cfg.Nested.Int)
	require.Equal(t, 8080, cfg.Nested.Port)
}
