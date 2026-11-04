package params

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetStringParam(t *testing.T) {
	args := map[string]interface{}{"key": "value", "wrong": 3}
	assert.Equal(t, "value", GetStringParam(args, "key", "default"))
	assert.Equal(t, "default", GetStringParam(args, "missing", "default"))
	assert.Equal(t, "default", GetStringParam(args, "wrong", "default"))
}

func TestGetBoolParam(t *testing.T) {
	args := map[string]interface{}{"key": true, "false": false, "wrong": "true"}
	assert.True(t, GetBoolParam(args, "key", false))
	assert.False(t, GetBoolParam(args, "false", true))
	assert.True(t, GetBoolParam(args, "missing", true))
	assert.True(t, GetBoolParam(args, "wrong", true))
}

func TestGetIntParam(t *testing.T) {
	args := map[string]interface{}{
		"float": float64(42),
		"int":   10,
		"wrong": strings.NewReader("bad"),
	}
	assert.Equal(t, 42, GetIntParam(args, "float", 0))
	assert.Equal(t, 10, GetIntParam(args, "int", 0))
	assert.Equal(t, 99, GetIntParam(args, "missing", 99))
	assert.Equal(t, 7, GetIntParam(args, "wrong", 7))
}

func TestGetFloatParam(t *testing.T) {
	args := map[string]interface{}{"key": 3.14, "wrong": 7}
	assert.Equal(t, 3.14, GetFloatParam(args, "key", 0.0))
	assert.Equal(t, 1.0, GetFloatParam(args, "missing", 1.0))
	assert.Equal(t, 2.0, GetFloatParam(args, "wrong", 2.0))
}

func TestGetBoolPtrParam(t *testing.T) {
	args := map[string]interface{}{"true": true, "false": false, "wrong": "true"}
	assert.Equal(t, boolPtr(true), GetBoolPtrParam(args, "true"))
	assert.Equal(t, boolPtr(false), GetBoolPtrParam(args, "false"))
	assert.Nil(t, GetBoolPtrParam(args, "missing"))
	assert.Nil(t, GetBoolPtrParam(args, "wrong"))
}

func TestGetStringSliceParam(t *testing.T) {
	args := map[string]interface{}{
		"list":  []interface{}{"a", "", "b", 3, nil, "c"},
		"wrong": "not-a-list",
	}
	assert.Equal(t, []string{"a", "b", "c"}, GetStringSliceParam(args, "list"))
	assert.Nil(t, GetStringSliceParam(args, "missing"))
	assert.Nil(t, GetStringSliceParam(args, "wrong"))
}

func boolPtr(v bool) *bool { return &v }
