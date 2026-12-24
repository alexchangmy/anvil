package ormcore

import (
	"database/sql/driver"
	"github.com/alexchangmy/anvil/database/codec"
	"github.com/alexchangmy/anvil/decimal"
	"github.com/alexchangmy/anvil/enum"
	"github.com/alexchangmy/anvil/fault"
	"github.com/alexchangmy/anvil/internal/callback"
	"github.com/alexchangmy/anvil/internal/safeerror"
	"github.com/alexchangmy/anvil/internal/sqlowner"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/temporal"
	"reflect"
	"strings"
	"sync"
	"time"
	"unsafe"
)

// ScalarCodec is the unrestricted ColumnOf fallback. Concrete framework codecs
// are selected non-generically; no V-by-underlying-type adaptations are emitted.
func ScalarCodec[V any]() codec.Codec[V] {
	typ := reflect.TypeFor[V]()
	if direct, ok := frameworkCodec(typ).(codec.Codec[V]); ok {
		return direct
	}
	if typ.PkgPath() == "github.com/alexchangmy/anvil/model" && strings.HasPrefix(typ.Name(), "ID[") {
		return codec.New(func(v V) (driver.Value, error) { return bindModelID(unsafe.Pointer(&v)) }, func(raw any) (v V, err error) { err = decodeModelID(raw, unsafe.Pointer(&v)); return }).WithParameterType(idRepresentation.ParameterType())
	}
	return codec.AnvilPrimitive[V](sqlowner.Metadata())
}

// NumberCodec selects only numeric representations. Decimal has its exact codec.
func NumberCodec[V any]() codec.Codec[V] {
	if c, ok := any(codec.Decimal()).(codec.Codec[V]); ok {
		return c
	}
	kind := reflect.TypeFor[V]().Kind()
	if !numericKind(kind) {
		return codec.Codec[V]{}
	}
	return codec.AnvilPrimitive[V](sqlowner.Metadata())
}

// TimeCodec retains the exact framework codec, with no representation adapter.
func TimeCodec[V any]() codec.Codec[V] {
	if c, ok := temporalCodec(reflect.TypeFor[V]()).(codec.Codec[V]); ok {
		return c
	}
	return codec.Codec[V]{}
}

// KeyScalarCodec accepts only the primitive kinds allowed for natural keys/enums.
func KeyScalarCodec[V any]() codec.Codec[V] {
	kind := reflect.TypeFor[V]().Kind()
	if kind != reflect.String && !integerKind(kind) {
		return codec.Codec[V]{}
	}
	return codec.AnvilPrimitive[V](sqlowner.Metadata())
}

func frameworkCodec(t reflect.Type) any {
	if t == reflect.TypeFor[decimal.Decimal]() {
		return codec.Decimal()
	}
	return temporalCodec(t)
}
func temporalCodec(t reflect.Type) any {
	switch t {
	case reflect.TypeFor[time.Time]():
		return codec.Time()
	case reflect.TypeFor[temporal.DateTime]():
		return codec.DateTime()
	case reflect.TypeFor[temporal.Date]():
		return codec.Date()
	case reflect.TypeFor[temporal.Time]():
		return codec.WallTime()
	case reflect.TypeFor[temporal.LocalDateTime]():
		return codec.LocalDateTime()
	}
	return nil
}

var idRepresentation = codec.ID[struct{}]()

func bindModelID(p unsafe.Pointer) (driver.Value, error) {
	return idRepresentation.Bind(*(*model.ID[struct{}])(p))
}
func decodeModelID(raw any, p unsafe.Pointer) error {
	v, err := idRepresentation.Decode(raw)
	if err == nil {
		*(*model.ID[struct{}])(p) = v
	}
	return err
}

// EnumCodec resolves generated descriptors after package initialization.
func EnumCodec[E interface {
	enum.Scalar
	EnumDescriptor() enum.Descriptor[E]
}]() (codec.Codec[E], func() error) {
	resolve := sync.OnceValue(func() enum.Descriptor[E] { var e E; return e.EnumDescriptor() })
	check := sync.OnceValue(func() error {
		if err := resolve().Validate(); err != nil {
			return safeerror.WrapFailure(fault.Invalid, "orm: invalid enum descriptor", err)
		}
		return nil
	})
	// The declaration is code of an application and has a goroutine of its own for
	// the first value. Every value is then only compared with the declared cases.
	declared := sync.OnceValue(func() (invalid error) {
		if err := callback.Isolated("enum descriptor", func() error { invalid = check(); return nil }); err != nil {
			return err
		}
		return invalid
	})
	base := codec.AnvilPrimitive[E](sqlowner.Metadata()).WithoutCollation()
	return codec.AnvilValidated(sqlowner.Metadata(), base, func(v E) error {
		if err := declared(); err != nil {
			return err
		}
		if !resolve().Contains(v) {
			return Invalid("orm: invalid enum value")
		}
		return nil
	}), check
}
