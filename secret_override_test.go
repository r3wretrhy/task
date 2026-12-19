package task_test

import (
	"bytes"
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/go-task/task/v3"
	"github.com/go-task/task/v3/taskfile/ast"
)

func TestSecretVars_OverridePreservesMasking(t *testing.T) {
	t.Parallel()

	t.Run("global CLI var merge keeps secret masked in logs", func(t *testing.T) {
		t.Parallel()
		var stdout, stderr bytes.Buffer
		e := task.NewExecutor(
			task.WithDir("testdata/secrets"),
			task.WithStdout(&stdout),
			task.WithStderr(&stderr),
		)
		require.NoError(t, e.Setup())

		globals := ast.NewVars(&ast.VarElement{
			Key:   "API_KEY",
			Value: ast.Var{Value: "cli-override-secret-xyz"},
		})
		e.Taskfile.Vars.Merge(globals, nil)

		require.NoError(t, e.Run(context.Background(), &task.Call{Task: "test-secret-masking"}))
		logs := stderr.String()
		assert.Contains(t, logs, "Using API key *****")
		assert.NotContains(t, logs, "cli-override-secret-xyz")
	})

	t.Run("global CLI var merge keeps secret masked in summary", func(t *testing.T) {
		t.Parallel()
		var stdout, stderr bytes.Buffer
		e := task.NewExecutor(
			task.WithDir("testdata/secrets"),
			task.WithSummary(true),
			task.WithStdout(&stdout),
			task.WithStderr(&stderr),
		)
		require.NoError(t, e.Setup())

		globals := ast.NewVars(&ast.VarElement{
			Key:   "API_KEY",
			Value: ast.Var{Value: "cli-override-secret-xyz"},
		})
		e.Taskfile.Vars.Merge(globals, nil)

		require.NoError(t, e.Run(context.Background(), &task.Call{Task: "test-secret-masking"}))
		out := stdout.String()
		assert.NotContains(t, out, "cli-override-secret-xyz")
	})

	t.Run("call var override keeps secret masked in logs", func(t *testing.T) {
		t.Parallel()
		var stdout, stderr bytes.Buffer
		e := task.NewExecutor(
			task.WithDir("testdata/secrets"),
			task.WithStdout(&stdout),
			task.WithStderr(&stderr),
		)
		require.NoError(t, e.Setup())

		callVars := ast.NewVars(&ast.VarElement{
			Key:   "API_KEY",
			Value: ast.Var{Value: "call-override-secret-xyz"},
		})
		require.NoError(t, e.Run(context.Background(), &task.Call{Task: "test-secret-masking", Vars: callVars}))
		logs := stderr.String()
		assert.Contains(t, logs, "Using API key *****")
		assert.NotContains(t, logs, "call-override-secret-xyz")
	})
}
