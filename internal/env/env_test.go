package env

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v4"

	"github.com/go-task/task/v3/taskfile/ast"
)

func TestGetFromVars_IntegerTypes(t *testing.T) {
	var parsed ast.Var
	require.NoError(t, yaml.Unmarshal([]byte("9223372036854775808"), &parsed))
	_, isUint64 := parsed.Value.(uint64)
	require.True(t, isUint64, "expected YAML to decode 9223372036854775808 as uint64")

	vars := ast.NewVars()
	vars.Set("TASK_TEST_UINT64", parsed)
	vars.Set("TASK_TEST_INT64", ast.Var{Value: int64(-42)})
	vars.Set("TASK_TEST_INT32", ast.Var{Value: int32(7)})
	vars.Set("TASK_TEST_UINT", ast.Var{Value: uint(99)})
	vars.Set("TASK_TEST_SLICE", ast.Var{Value: []string{"ignored"}})

	got := GetFromVars(vars)
	require.True(t, slices.Contains(got, "TASK_TEST_UINT64=9223372036854775808"))
	require.True(t, slices.Contains(got, "TASK_TEST_INT64=-42"))
	require.True(t, slices.Contains(got, "TASK_TEST_INT32=7"))
	require.True(t, slices.Contains(got, "TASK_TEST_UINT=99"))
	require.False(t, slices.Contains(got, "TASK_TEST_SLICE=[ignored]"))
}
