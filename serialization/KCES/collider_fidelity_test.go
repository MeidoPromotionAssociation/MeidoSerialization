package KCES

import (
	"strings"
	"testing"
)

func TestColliderPayloadRejectsUnknownUnionTag(t *testing.T) {
	data := lengthPrefixedIndexedTestValue(t, []any{
		int64(1000),
		[]any{
			[]any{int64(255), []any{}},
		},
		nil,
	})
	if _, err := DecodeKCESPayload(data, ".dbcol"); err == nil || !strings.Contains(err.Error(), "unsupported collider type") {
		t.Fatalf("DecodeKCESPayload() error = %v, want unsupported collider type", err)
	}
}

func TestColliderPayloadRejectsSparseRawFallback(t *testing.T) {
	data := lengthPrefixedIndexedTestValue(t, []any{
		int64(1000),
		[]any{
			[]any{int64(1000), int64(0), []any{}},
		},
	})
	if _, err := DecodeKCESPayload(data, ".limbcol"); err == nil {
		t.Fatal("malformed collider payload unexpectedly decoded")
	}
}
