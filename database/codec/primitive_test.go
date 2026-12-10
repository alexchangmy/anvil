package codec_test

import (
	"github.com/alexchangmy/anvil/database/codec"
	"github.com/alexchangmy/anvil/internal/sqlowner"
	"testing"
)

func TestPrimitiveCapability(t *testing.T) {
	if err := codec.AnvilPrimitive[int](sqlowner.MetadataSeal{}).Validate(); err == nil {
		t.Fatal("zero capability accepted")
	}
	if err := codec.AnvilPrimitive[struct{}](sqlowner.Metadata()).Validate(); err == nil {
		t.Fatal("unsupported representation accepted")
	}
	if err := codec.AnvilPrimitive[int](sqlowner.Metadata()).Validate(); err != nil {
		t.Fatal(err)
	}
}
