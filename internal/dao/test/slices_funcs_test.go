package test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSlicefs(t *testing.T) {
	arr := []string{"a", "b", "b"}
	arr = slices.DeleteFunc(arr, func(e string) bool {
		return e == "b"
	})
	assert.Equal(t, 1, len(arr))
	assert.Equal(t, "a", arr[0])
}
