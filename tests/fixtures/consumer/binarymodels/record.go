package binarymodels

import (
	"encoding/hex"
	"slices"

	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/value"
)

type Payload []byte
type Input []byte

//anvil:model table=binary_records var=Records key=ID identity=false
type Record struct {
	ID      int
	Body    Payload `anvil:"input=Input"`
	Raw     []byte
	Note    value.Nullable[Payload] `anvil:"input=Input"`
	Encoded string                  `anvil:"input=Input"`
}

func (Record) MutateBody(v Input) (Payload, error)   { return Payload(slices.Clone(v)), nil }
func (Record) MutateNote(v Input) (Payload, error)   { return Payload(slices.Clone(v)), nil }
func (Record) MutateEncoded(v Input) (string, error) { return hex.EncodeToString(v), nil }

type View struct {
	Body Payload
	Note value.Nullable[Payload]
}

// Draft captures input buffers; assignments preserve omitted, NULL and empty values.
func Draft(id int, input Input) []orm.Assignment[Record] {
	return []orm.Assignment[Record]{orm.Set(Records.Key(), id), orm.Set(Records.Body, input), orm.Set(Records.Raw, []byte{}), orm.SetNull(Records.Note), orm.Set(Records.Encoded, input)}
}

func Matching(body Payload) orm.Predicate[Record] { return orm.Eq(Records.Body, body) }
func NullableView() expr.Expression[Record, Payload, value.Nullable[Payload]] {
	return expr.Value(Records.Note)
}
func Nulls() orm.Predicate[Record] { return orm.IsNull(Records.Note) }
func ChangeBody(input Input) orm.ConflictUpdate[Record] {
	return orm.ConflictSet(Records.Body, input)
}
func BinaryChanges(before, after Record) (orm.Changes[Record], error) {
	return orm.Compare(Records.Table, value.Set(before), value.Set(after), orm.Set(Records.Body, Input(after.Body)))
}
