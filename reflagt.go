// Package reflagt implements reflection-based extensions for the Go standard
// library [flag] package.
package reflagt

import (
	"encoding"
	"flag"
	"log"
	"reflect"
	"time"
)

// FlagSet provides reflection-based extensions for a [flag.FlagSet].
type FlagSet struct {
	*flag.FlagSet
}

// CommandLine is the default set of command-line flags, parsed from [os.Args].
//
// Wraps [flag.CommandLine].
var CommandLine = FlagSet{flag.CommandLine}

// Reflects flags from the command line into exported fields of the provided
// struct v.
//
// See [FlagSet.StructVar] for more details.
func StructVar(v any) {
	CommandLine.StructVar(v)
}

// Reflects flags from the FlagSet into exported fields of the provided struct
// v.
//
// Flag parameters are specified using the "flag" and "usage" struct tags:
//
//	type exampleFlags struct {
//		Foo     string        `flag:"foo" usage:"example foo usage"`
//		Bar     int           `flag:"bar" usage:"example bar usage"`
//		Bazzite time.Duration `flag:"baz" usage:"example baz usage"`
//	}
func (f FlagSet) StructVar(v any) {
	f.fieldVars(nil, reflect.ValueOf(v))
}

func (f FlagSet) fieldVars(field *reflect.StructField, value reflect.Value) {
	if field != nil {
		if !field.IsExported() {
			return
		}
		if name, ok := field.Tag.Lookup("flag"); ok {
			usage := field.Tag.Get("usage")
			f.reflectVar(value, name, usage)
		}
	}

	value = deref(value)
	if value.Kind() != reflect.Struct {
		return
	}

	for i := 0; i < value.Type().NumField(); i++ {
		child := value.Type().Field(i)
		v := value.Field(i)
		if v.Kind() != reflect.Pointer {
			v = v.Addr()
		}

		f.fieldVars(&child, v)
	}
}

func (f FlagSet) reflectVar(value reflect.Value, name, usage string) {
	switch v := value.Interface().(type) {
	case flag.Value:
		f.Var(v, name, usage)
	case interface {
		encoding.TextMarshaler
		encoding.TextUnmarshaler
	}:
		f.TextVar(v, name, v, usage)
	case *bool:
		f.BoolVar(v, name, *v, usage)
	case *time.Duration:
		f.DurationVar(v, name, *v, usage)
	case *float64:
		f.Float64Var(v, name, *v, usage)
	case *int64:
		f.Int64Var(v, name, *v, usage)
	case *int:
		f.IntVar(v, name, *v, usage)
	case *string:
		f.StringVar(v, name, *v, usage)
	case *uint:
		f.UintVar(v, name, *v, usage)
	case *uint64:
		f.Uint64Var(v, name, *v, usage)
	default:
		log.Panicf("reflected flag %q of type %T is not assignable to flag.Value", name, v)
	}
}

func deref(v reflect.Value) reflect.Value {
	for {
		switch v.Kind() {
		case reflect.Interface, reflect.Pointer:
			v = v.Elem()
		default:
			return v
		}
	}
}
