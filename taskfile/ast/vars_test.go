package ast

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestVars_ToCacheMap(t *testing.T) {
	t.Parallel()

	t.Run("nil receiver returns nil", func(t *testing.T) {
		t.Parallel()
		var vars *Vars
		assert.Nil(t, vars.ToCacheMap())
	})

	t.Run("empty vars returns empty map", func(t *testing.T) {
		t.Parallel()
		vars := NewVars()
		m := vars.ToCacheMap()
		assert.NotNil(t, m)
		assert.Empty(t, m)
	})

	t.Run("static values are included", func(t *testing.T) {
		t.Parallel()
		vars := NewVars(
			&VarElement{Key: "FOO", Value: Var{Value: "bar"}},
			&VarElement{Key: "NUM", Value: Var{Value: 42}},
		)
		m := vars.ToCacheMap()
		assert.Equal(t, map[string]any{"FOO": "bar", "NUM": 42}, m)
	})

	t.Run("live values take precedence over static values", func(t *testing.T) {
		t.Parallel()
		vars := NewVars(
			&VarElement{Key: "FOO", Value: Var{Value: "bar", Live: "live-bar"}},
		)
		m := vars.ToCacheMap()
		assert.Equal(t, map[string]any{"FOO": "live-bar"}, m)
	})

	t.Run("dynamic variables are excluded", func(t *testing.T) {
		t.Parallel()
		sh := "echo hello"
		vars := NewVars(
			&VarElement{Key: "STATIC", Value: Var{Value: "ok"}},
			&VarElement{Key: "DYNAMIC", Value: Var{Sh: &sh}},
		)
		m := vars.ToCacheMap()
		assert.Equal(t, map[string]any{"STATIC": "ok"}, m)
	})
}

func TestVars_MergePreservesSecret(t *testing.T) {
	t.Parallel()

	t.Run("Merge keeps secret flag when overriding secret var", func(t *testing.T) {
		t.Parallel()
		dst := NewVars(
			&VarElement{Key: "API_TOKEN", Value: Var{Value: "placeholder", Secret: true}},
			&VarElement{Key: "PUBLIC", Value: Var{Value: "old"}},
		)
		src := NewVars(
			&VarElement{Key: "API_TOKEN", Value: Var{Value: "real-token"}},
			&VarElement{Key: "PUBLIC", Value: Var{Value: "new"}},
		)
		dst.Merge(src, nil)

		tok, ok := dst.Get("API_TOKEN")
		assert.True(t, ok)
		assert.Equal(t, "real-token", tok.Value)
		assert.True(t, tok.Secret)

		pub, ok := dst.Get("PUBLIC")
		assert.True(t, ok)
		assert.Equal(t, "new", pub.Value)
		assert.False(t, pub.Secret)

		// Source var must not be mutated
		srcTok, _ := src.Get("API_TOKEN")
		assert.False(t, srcTok.Secret)
	})

	t.Run("ReverseMerge keeps secret flag when existing var is secret", func(t *testing.T) {
		t.Parallel()
		dst := NewVars(
			&VarElement{Key: "API_TOKEN", Value: Var{Value: "real-token"}},
		)
		other := NewVars(
			&VarElement{Key: "API_TOKEN", Value: Var{Value: "placeholder", Secret: true}},
		)
		dst.ReverseMerge(other, nil)

		tok, ok := dst.Get("API_TOKEN")
		assert.True(t, ok)
		assert.Equal(t, "real-token", tok.Value)
		assert.True(t, tok.Secret)
	})
}
