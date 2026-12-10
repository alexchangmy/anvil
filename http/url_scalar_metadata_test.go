package http_test

import (
	"encoding/json"
	"testing"

	"github.com/alexchangmy/anvil/contract"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

func TestSerializedURLMetadataRetainsSyntaxAndOwnsCases(t *testing.T) {
	info := anvilhttp.URLScalarInfo{Syntax: anvilhttp.EnumURLSyntax, Value: contract.Type{ID: "State", Kind: contract.StringKind, Cases: []json.RawMessage{json.RawMessage(`"ready"`)}}}
	copy, err := info.Normalize()
	if err != nil {
		t.Fatal(err)
	}
	copy.Value.Cases[0][1] = 'x'
	if string(info.Value.Cases[0]) != `"ready"` {
		t.Fatal("cases alias input")
	}
	for _, syntax := range []anvilhttp.URLSyntax{anvilhttp.IntegerURLSyntax, anvilhttp.ModelIDURLSyntax, anvilhttp.BooleanURLSyntax, "unknown"} {
		info.Syntax = syntax
		if _, err := info.Normalize(); err == nil {
			t.Fatal("inconsistent syntax accepted")
		}
	}
	info.Syntax = anvilhttp.CustomURLSyntax
	if normalized, err := info.Normalize(); err != nil || normalized.Syntax != anvilhttp.CustomURLSyntax {
		t.Fatal("custom syntax was inferred as native", err)
	}
}
