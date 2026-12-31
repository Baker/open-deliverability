package actions

import (
	"context"
	"reflect"
	"unsafe"

	"app/dnsbl"
)

// SeedSendingPTRTimeout builds a failed PTR lookup answer for S5 tests and dev demos without dnsbl fixture helpers.
func SeedSendingPTRTimeout(err error) dnsbl.PTRAnswer {
	if err == nil {
		err = context.DeadlineExceeded
	}
	var ans dnsbl.PTRAnswer
	setDNSBAnswerMeta(&ans, dnsbl.OutcomeTimeout, err)
	return ans
}

func setDNSBAnswerMeta(target any, outcome dnsbl.Outcome, err error) {
	v := reflect.ValueOf(target).Elem()
	meta := v.FieldByName("lookupMeta")
	ptr := unsafe.Pointer(meta.UnsafeAddr())
	rf := reflect.NewAt(meta.Type(), ptr).Elem()
	rf.FieldByName("Outcome").Set(reflect.ValueOf(outcome))
	rf.FieldByName("Err").Set(reflect.ValueOf(err))
}
