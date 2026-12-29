package sensu

import (
	"bytes"
	"io"
	"log"
	"os"
	"strings"
	"testing"

	corev2 "github.com/sensu/core/v2"
	"github.com/stretchr/testify/assert"
)

func TestSetOptionValue_String(t *testing.T) {
	finalValue := ""
	option := stringOpt
	option.Value = &finalValue
	err := option.SetValue("abc")
	assert.Nil(t, err)
	assert.Equal(t, "abc", finalValue)
}

func TestSetOptionValue_EmptyString(t *testing.T) {
	finalValue := ""
	option := stringOpt
	option.Value = &finalValue
	err := option.SetValue("")
	assert.Nil(t, err)
	assert.Equal(t, "", finalValue)
}

func TestSetOptionValue_Slice(t *testing.T) {
	finalValue := []string{"def"}
	option := stringSliceOpt
	option.Value = &finalValue
	err := option.SetValue("abc")
	assert.Nil(t, err)
	assert.Equal(t, []string{"abc"}, finalValue)
}

func TestSetOptionValue_SliceJSON(t *testing.T) {
	finalValue := []string{"def"}
	option := stringSliceOpt
	option.Value = &finalValue
	err := option.SetValue(`["abc"]`)
	assert.Nil(t, err)
	assert.Equal(t, []string{"abc"}, finalValue)
}

func TestSetOptionValue_IntSlice(t *testing.T) {
	finalValue := []int{42}
	option := intSliceOpt
	option.Value = &finalValue
	err := option.SetValue(`[42]`)
	assert.Nil(t, err)
	assert.Equal(t, []int{42}, finalValue)
}

func TestSetOptionValue_Map(t *testing.T) {
	finalValue := map[string]string{"abc": "def"}
	option := stringMapOpt
	option.Value = &finalValue
	err := option.SetValue(`{"abc":"def"}`)
	assert.Nil(t, err)
	assert.Equal(t, map[string]string{"abc": "def"}, finalValue)

}

func TestSetOptionValue_EmptySlice(t *testing.T) {
	finalValue := []string{"def"}
	option := stringSliceOpt
	option.Value = &finalValue
	err := option.SetValue("")
	assert.Nil(t, err)
	assert.Equal(t, []string{""}, finalValue)
}

func TestSetOptionValue_JSONArray(t *testing.T) {
	var finalValue []string
	option := stringSliceOpt
	option.Value = &finalValue
	err := option.SetValue(`["abc","def"]`)
	assert.Nil(t, err)
	assert.Equal(t, []string{"abc", "def"}, finalValue)
}

func TestSetOptionValue_ValidUint64(t *testing.T) {
	var finalValue uint64
	option := uint64Opt
	option.Value = &finalValue
	err := option.SetValue("123")
	assert.Nil(t, err)
	assert.Equal(t, uint64(123), finalValue)
}

func TestSetOptionValue_InvalidUint64(t *testing.T) {
	var finalValue uint64
	option := uint64Opt
	option.Value = &finalValue
	err := option.SetValue("abc")
	assert.NotNil(t, err)
	assert.Equal(t, uint64(0), finalValue)
}

func TestSetOptionValue_TrueBool(t *testing.T) {
	var finalValue bool
	option := boolOpt
	option.Value = &finalValue
	err := option.SetValue("true")
	assert.Nil(t, err)
	assert.Equal(t, true, finalValue)
}

func TestSetOptionValue_FalseBool(t *testing.T) {
	finalValue := true
	option := boolOpt
	option.Value = &finalValue
	err := option.SetValue("false")
	assert.Nil(t, err)
	assert.Equal(t, false, finalValue)
}

func TestSetOptionValue_Int64(t *testing.T) {
	var value int64
	option := int64Opt
	option.Value = &value
	assert.NoError(t, option.SetValue("42"))
	assert.Equal(t, value, int64(42))
}

func TestSetOptionValue_InvalidBool(t *testing.T) {
	var finalValue bool
	option := boolOpt
	option.Value = &finalValue
	err := option.SetValue("yes")
	assert.NotNil(t, err)
	assert.Equal(t, false, finalValue)
}

func getFileReader(file string) io.Reader {
	reader, _ := os.Open(file)
	return reader
}

func clearEnvironment() {
	_ = os.Unsetenv("ENV_1")
	_ = os.Unsetenv("ENV_2")
	_ = os.Unsetenv("ENV_3")
}

func TestSetOptionValueAllow(t *testing.T) {
	var value string
	option := PluginConfigOption[string]{
		Argument:  "foobar",
		Default:   "default",
		Env:       "ENV_1",
		Path:      "path1",
		Shorthand: "d",
		Usage:     "First argument",
		Secret:    true,
		Allow:     []string{"allowed"},
		Value:     &value,
	}
	if err := option.SetValue("default"); err != nil {
		t.Errorf("expected nil error, got %v", err)
	}
	if err := option.SetValue("allowed"); err != nil {
		t.Errorf("expected nil error, got %v", err)
	}
	if err := option.SetValue(""); err == nil {
		t.Error("expected non-nil error")
	}
	if err := option.SetValue("nein"); err == nil {
		t.Error("expected non-nil error")
	}
}

func TestSetOptionvalueRestrict(t *testing.T) {
	var value string
	option := PluginConfigOption[string]{
		Argument:  "foobar",
		Default:   "default",
		Env:       "ENV_1",
		Path:      "path1",
		Shorthand: "d",
		Usage:     "First argument",
		Secret:    true,
		Restrict:  []string{"restricted"},
		Value:     &value,
	}
	if err := option.SetValue("good"); err != nil {
		t.Errorf("expected nil error, got %s", err)
	}
	if err := option.SetValue("restricted"); err == nil {
		t.Error("expected non-nil error")
	}
}

func TestSetOptionValueAllowAndRestrict(t *testing.T) {
	var value string
	option := PluginConfigOption[string]{
		Argument:  "foobar",
		Default:   "default",
		Env:       "ENV_1",
		Path:      "path1",
		Shorthand: "d",
		Usage:     "First argument",
		Secret:    true,
		Allow:     []string{"allowed"},
		Restrict:  []string{"allowed"},
		Value:     &value,
	}
	if err := option.SetValue("default"); err != nil {
		t.Errorf("expected nil error, got %v", err)
	}
	if err := option.SetValue("allowed"); err != nil {
		t.Errorf("expected nil error, got %v", err)
	}
	if err := option.SetValue(""); err == nil {
		t.Error("expected non-nil error")
	}
	if err := option.SetValue("nein"); err == nil {
		t.Error("expected non-nil error")
	}
}

func TestSetSliceOptionValueAllow(t *testing.T) {
	var value []string
	option := SlicePluginConfigOption[string]{
		Argument:  "foobar",
		Default:   []string{"default"},
		Env:       "ENV_1",
		Path:      "path1",
		Shorthand: "d",
		Usage:     "First argument",
		Secret:    true,
		Allow:     []string{"allowed"},
		Value:     &value,
	}
	if err := option.SetValue("default"); err != nil {
		t.Errorf("expected nil error, got %v", err)
	}
	if err := option.SetValue(`["default"]`); err != nil {
		t.Errorf("expected nil error, got %v", err)
	}
	if err := option.SetValue("allowed"); err != nil {
		t.Errorf("expected nil error, got %v", err)
	}
	if err := option.SetValue(`["allowed"]`); err != nil {
		t.Errorf("expected nil error, got %v", err)
	}
	if err := option.SetValue(`[""]`); err == nil {
		t.Error("expected non-nil error")
	}
	if err := option.SetValue(""); err == nil {
		t.Error("expected non-nil error")
	}
	if err := option.SetValue("nein"); err == nil {
		t.Error("expected non-nil error")
	}
	if err := option.SetValue(`["nein"]`); err == nil {
		t.Error("expected non-nil error")
	}
}

func TestSetSliceOptionvalueRestrict(t *testing.T) {
	var value []string
	option := SlicePluginConfigOption[string]{
		Argument:  "foobar",
		Default:   []string{"default"},
		Env:       "ENV_1",
		Path:      "path1",
		Shorthand: "d",
		Usage:     "First argument",
		Secret:    true,
		Restrict:  []string{"restricted"},
		Value:     &value,
	}
	if err := option.SetValue("good"); err != nil {
		t.Errorf("expected nil error, got %s", err)
	}
	if err := option.SetValue(`["good"]`); err != nil {
		t.Errorf("expected nil error, got %s", err)
	}
	if err := option.SetValue("restricted"); err == nil {
		t.Error("expected non-nil error")
	}
	if err := option.SetValue(`["restricted"]`); err == nil {
		t.Error("expected non-nil error")
	}
}

func TestSetSliceOptionValueAllowAndRestrict(t *testing.T) {
	var value []string
	option := SlicePluginConfigOption[string]{
		Argument:  "foobar",
		Default:   []string{"default"},
		Env:       "ENV_1",
		Path:      "path1",
		Shorthand: "d",
		Usage:     "First argument",
		Secret:    true,
		Allow:     []string{"allowed"},
		Restrict:  []string{"allowed"},
		Value:     &value,
	}
	if err := option.SetValue("default"); err != nil {
		t.Errorf("expected nil error, got %v", err)
	}
	if err := option.SetValue(`["default"]`); err != nil {
		t.Errorf("expected nil error, got %v", err)
	}
	if err := option.SetValue("allowed"); err != nil {
		t.Errorf("expected nil error, got %v", err)
	}
	if err := option.SetValue(`["allowed"]`); err != nil {
		t.Errorf("expected nil error, got %v", err)
	}
	if err := option.SetValue(""); err == nil {
		t.Error("expected non-nil error")
	}
	if err := option.SetValue(`"[]"`); err == nil {
		t.Error("expected non-nil error")
	}
	if err := option.SetValue("nein"); err == nil {
		t.Error("expected non-nil error")
	}
	if err := option.SetValue(`["nein"]`); err == nil {
		t.Error("expected non-nil error")
	}
}

func TestSetMapOptionValueAllow(t *testing.T) {
	var value map[string]string
	option := MapPluginConfigOption[string]{
		Argument:  "foobar",
		Default:   map[string]string{"key": "default"},
		Env:       "ENV_1",
		Path:      "path1",
		Shorthand: "d",
		Usage:     "First argument",
		Secret:    true,
		Allow:     map[string]string{"key": "allowed"},
		Value:     &value,
	}
	if err := option.SetValue(`{"key":"default"}`); err != nil {
		t.Errorf("expected nil error, got %v", err)
	}
	if err := option.SetValue(`{"key":"allowed"}`); err != nil {
		t.Errorf("expected nil error, got %v", err)
	}
	if err := option.SetValue(`{"key":"notallowed"}`); err == nil {
		t.Error("expected non-nil error")
	}
	if err := option.SetValue(`{"quay":"allowed"}`); err == nil {
		t.Error("expected non-nil error")
	}
}

func TestSetMapOptionvalueRestrict(t *testing.T) {
	var value map[string]string
	option := MapPluginConfigOption[string]{
		Argument:  "foobar",
		Default:   map[string]string{"key": "default"},
		Env:       "ENV_1",
		Path:      "path1",
		Shorthand: "d",
		Usage:     "First argument",
		Secret:    true,
		Restrict:  map[string]string{"key": "restricted"},
		Value:     &value,
	}
	if err := option.SetValue(`{"key":"good"}`); err != nil {
		t.Errorf("expected nil error, got %s", err)
	}
	if err := option.SetValue(`{"key":"restricted"}`); err == nil {
		t.Error("expected non-nil error")
	}
}

func TestSetMapOptionValueAllowAndRestrict(t *testing.T) {
	var value map[string]string
	option := MapPluginConfigOption[string]{
		Argument:  "foobar",
		Default:   map[string]string{"key": "default"},
		Env:       "ENV_1",
		Path:      "path1",
		Shorthand: "d",
		Usage:     "First argument",
		Secret:    true,
		Allow:     map[string]string{"key": "allowed"},
		Restrict:  map[string]string{"key": "allowed"},
		Value:     &value,
	}
	if err := option.SetValue(`{"key":"default"}`); err != nil {
		t.Errorf("expected nil error, got %v", err)
	}
	if err := option.SetValue(`{"key":"allowed"}`); err != nil {
		t.Errorf("expected nil error, got %v", err)
	}
	if err := option.SetValue(`{"key":"nein"}`); err == nil {
		t.Error("expected non-nil error")
	}
}

// a framework whose Init failed early must exit, not panic
func TestExecute_NilWorkflow(t *testing.T) {
	framework := pluginFramework{config: &PluginConfig{Name: "test"}, errorExitStatus: 1}
	assert.Error(t, framework.Init())

	var exitStatus int
	assert.NotNil(t, framework.errorLogFunction)
	framework.exitFunction = func(i int) { exitStatus = i }
	framework.errorLogFunction = func(string, ...interface{}) {}
	assert.NotPanics(t, framework.Execute)
	assert.Equal(t, 1, exitStatus)
}

func TestConfigurationOverrides_RedactsSecrets(t *testing.T) {
	var buf bytes.Buffer
	writer := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(writer)

	var scalar, plain string
	var slice []string
	var mapping map[string]string
	options := []ConfigOption{
		&PluginConfigOption[string]{Path: "scalar", Secret: true, Value: &scalar},
		&SlicePluginConfigOption[string]{Path: "slice", Secret: true, Value: &slice},
		&MapPluginConfigOption[string]{Path: "map", Secret: true, Value: &mapping},
		&PluginConfigOption[string]{Path: "plain", Value: &plain},
	}
	event := &corev2.Event{Check: &corev2.Check{ObjectMeta: corev2.ObjectMeta{Annotations: map[string]string{
		"ks/scalar": "hunter1",
		"ks/slice":  "hunter2",
		"ks/map":    `{"key":"hunter3"}`,
		"ks/plain":  "visible",
	}}}}

	assert.NoError(t, configurationOverrides(&PluginConfig{Keyspace: "ks"}, options, event, true))
	assert.NotContains(t, buf.String(), "hunter")
	assert.Equal(t, 3, strings.Count(buf.String(), "([redacted])"))
	assert.Contains(t, buf.String(), "ks/scalar")
	assert.Contains(t, buf.String(), `("visible")`)
}

func TestSetOptionValue_RedactsSecretErrors(t *testing.T) {
	var number int
	var numbers []int
	var mapping map[string]string
	for name, err := range map[string]error{
		"scalar parse":    (&PluginConfigOption[int]{Secret: true, Value: &number}).SetValue("hunter2"),
		"scalar restrict": (&PluginConfigOption[int]{Secret: true, Value: &number, Restrict: []int{987}}).SetValue("987"),
		"scalar allow":    (&PluginConfigOption[int]{Secret: true, Value: &number, Allow: []int{654}}).SetValue("987"),
		"slice parse":     (&SlicePluginConfigOption[int]{Secret: true, Value: &numbers}).SetValue("hunter2"),
		"slice restrict":  (&SlicePluginConfigOption[int]{Secret: true, Value: &numbers, Restrict: []int{987}}).SetValue("[987]"),
		"slice allow":     (&SlicePluginConfigOption[int]{Secret: true, Value: &numbers, Allow: []int{654}}).SetValue("[987]"),
		"map parse":       (&MapPluginConfigOption[string]{Secret: true, Value: &mapping}).SetValue(`{"key":987}`),
		"map restrict": (&MapPluginConfigOption[string]{Secret: true, Value: &mapping,
			Restrict: map[string]string{"key": "987"}}).SetValue(`{"key":"987"}`),
		"map allow": (&MapPluginConfigOption[string]{Secret: true, Value: &mapping,
			Allow: map[string]string{"key": "654"}}).SetValue(`{"key":"987"}`),
	} {
		if assert.Error(t, err, name) {
			assert.NotContains(t, err.Error(), "hunter2", name)
			assert.NotContains(t, err.Error(), "987", name)
			assert.NotContains(t, err.Error(), "654", name)
			assert.Contains(t, err.Error(), "[redacted]", name)
		}
	}
}

func TestSetMapOptionValue_ZeroValues(t *testing.T) {
	var value map[string]int
	set := func(allow, restrict map[string]int, input string) error {
		value = nil
		option := MapPluginConfigOption[int]{Value: &value, Allow: allow, Restrict: restrict}
		return option.SetValue(input)
	}

	// unlisted keys do not match a zero value
	assert.NoError(t, set(nil, nil, `{"a":0}`))
	assert.NoError(t, set(nil, map[string]int{"b": 1}, `{"a":0}`))
	assert.Error(t, set(map[string]int{"b": 1}, nil, `{"a":0}`))

	// explicitly listed zero values still do
	assert.NoError(t, set(map[string]int{"a": 0}, nil, `{"a":0}`))
	assert.Error(t, set(nil, map[string]int{"a": 0}, `{"a":0}`))
}
