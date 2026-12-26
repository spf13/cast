package cast_test

import (
	"testing"

	"github.com/spf13/cast"
)

type unsupportedMapKey struct{}

func assertUnsupportedMapKey[T any](t *testing.T, convert func() (map[string]T, error)) {
	t.Helper()

	got, err := convert()
	if err == nil {
		t.Error("conversion with an unsupported key returned a nil error")
	}
	if len(got) != 0 {
		t.Errorf("conversion with an unsupported key returned %#v, expected no entries", got)
	}
}

func TestStringMapKeyErrors(t *testing.T) {
	t.Run("map with string values", func(t *testing.T) {
		assertUnsupportedMapKey(t, func() (map[string]string, error) {
			return cast.ToStringMapStringE(map[any]string{unsupportedMapKey{}: "secret"})
		})
	})

	t.Run("map with interface values", func(t *testing.T) {
		assertUnsupportedMapKey(t, func() (map[string]string, error) {
			return cast.ToStringMapStringE(map[any]any{unsupportedMapKey{}: "secret"})
		})
	})

	t.Run("map of interfaces", func(t *testing.T) {
		assertUnsupportedMapKey(t, func() (map[string]any, error) {
			return cast.ToStringMapE(map[any]any{unsupportedMapKey{}: "secret"})
		})
	})

	t.Run("map of bools", func(t *testing.T) {
		assertUnsupportedMapKey(t, func() (map[string]bool, error) {
			return cast.ToStringMapBoolE(map[any]any{unsupportedMapKey{}: true})
		})
	})
}

func TestStringMapPreservesEmptyKey(t *testing.T) {
	got, err := cast.ToStringMapStringE(map[any]string{"": "safe"})
	if err != nil {
		t.Fatalf("valid empty-string key returned an error: %v", err)
	}
	if got[""] != "safe" {
		t.Fatalf("empty-string key contains %q, expected %q", got[""], "safe")
	}
}
