package testkit

import (
	"encoding/json"

	"github.com/stretchr/testify/require"
)

func MustJSON(t TestingT, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	require.NoError(t, err)
	return b
}

func MustUnmarshal[T any](t TestingT, b []byte) T {
	t.Helper()
	var out T
	require.NoError(t, json.Unmarshal(b, &out))
	return out
}
