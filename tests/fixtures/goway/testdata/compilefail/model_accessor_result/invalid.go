package model_accessor_result

import m "anvil.test/goway/models/mutators"

func invalid(v m.Member) int { result, _ := v.AccessEmail(); return result }
