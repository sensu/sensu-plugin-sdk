package sensu

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log"
	"os"
	"strings"
	"testing"

	corev2 "github.com/sensu/core/v2"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

func setupFlags(t *testing.T, options ...ConfigOption) *cobra.Command {
	t.Helper()
	viper.Reset()
	cmd := &cobra.Command{}
	for _, option := range options {
		require.NoError(t, option.SetupFlag(cmd))
	}
	return cmd
}

func TestSetupFlag_SliceAndMapDefaults(t *testing.T) {
	var (
		bools    []bool
		float32s []float32
		float64s []float64
		ints     map[string]int
		int64s   map[string]int64
		noBools  []bool
		noInts   map[string]int
	)
	options := []ConfigOption{
		&SlicePluginConfigOption[bool]{Argument: "bools", Env: "SDK_BOOLS", Value: &bools, Default: []bool{true}},
		&SlicePluginConfigOption[float32]{Argument: "float32s", Env: "SDK_FLOAT32S", Value: &float32s, Default: []float32{1.5}},
		&SlicePluginConfigOption[float64]{Argument: "float64s", Env: "SDK_FLOAT64S", Value: &float64s, Default: []float64{0.1}},
		&MapPluginConfigOption[int]{Argument: "ints", Env: "SDK_INTS", Value: &ints, Default: map[string]int{"a": 1}},
		&MapPluginConfigOption[int64]{Argument: "int64s", Env: "SDK_INT64S", Value: &int64s, Default: map[string]int64{"a": 2}},
		&SlicePluginConfigOption[bool]{Argument: "no-bools", Value: &noBools},
		&MapPluginConfigOption[int]{Argument: "no-ints", Value: &noInts},
	}
	envs := []string{"SDK_BOOLS", "SDK_FLOAT32S", "SDK_FLOAT64S", "SDK_INTS", "SDK_INT64S"}

	for _, env := range envs {
		t.Setenv(env, "")
	}
	setupFlags(t, options...)
	assert.Equal(t, []bool{true}, bools)
	assert.Equal(t, []float32{1.5}, float32s)
	assert.Equal(t, []float64{0.1}, float64s)
	assert.Equal(t, map[string]int{"a": 1}, ints)
	assert.Equal(t, map[string]int64{"a": 2}, int64s)
	assert.Nil(t, noBools)
	assert.Equal(t, map[string]int{}, noInts)

	// env vars for these types are still not parsed
	for _, env := range envs {
		t.Setenv(env, "1")
	}
	setupFlags(t, options...)
	assert.Empty(t, bools)
	assert.Empty(t, float32s)
	assert.Empty(t, float64s)
	assert.Empty(t, ints)
	assert.Empty(t, int64s)
}

func TestSetValue_DoesNotMutateDefault(t *testing.T) {
	var (
		strs    []string
		numbers []int
		floats  []float64
		strMap  map[string]string
		intMap  map[string]int
	)
	strOpt := &SlicePluginConfigOption[string]{Argument: "strs", Value: &strs, Default: []string{"default"}, Allow: []string{"allowed"}}
	numOpt := &SlicePluginConfigOption[int]{Argument: "numbers", Value: &numbers, Default: []int{1}, Allow: []int{2}}
	floatOpt := &SlicePluginConfigOption[float64]{Argument: "floats", Value: &floats, Default: []float64{1}, Allow: []float64{2}}
	strMapOpt := &MapPluginConfigOption[string]{Argument: "str-map", Value: &strMap,
		Default: map[string]string{"k": "default"}, Allow: map[string]string{"k": "allowed"}}
	intMapOpt := &MapPluginConfigOption[int]{Argument: "int-map", Value: &intMap,
		Default: map[string]int{"k": 1}, Allow: map[string]int{"k": 2}}
	setupFlags(t, strOpt, numOpt, floatOpt, strMapOpt, intMapOpt)

	assert.Error(t, strOpt.SetValue(`["evil"]`))
	assert.Equal(t, []string{"default"}, strOpt.Default)
	assert.Error(t, numOpt.SetValue(`[9]`))
	assert.Equal(t, []int{1}, numOpt.Default)
	assert.Error(t, floatOpt.SetValue(`[9]`))
	assert.Equal(t, []float64{1}, floatOpt.Default)
	assert.Error(t, strMapOpt.SetValue(`{"k":"evil"}`))
	assert.Equal(t, map[string]string{"k": "default"}, strMapOpt.Default)
	assert.Error(t, intMapOpt.SetValue(`{"k":9}`))
	assert.Equal(t, map[string]int{"k": 1}, intMapOpt.Default)

	// annotations still merge into the default entries
	setupFlags(t, strMapOpt)
	strMapOpt.Allow = map[string]string{"other": "x"}
	assert.NoError(t, strMapOpt.SetValue(`{"other":"x"}`))
	assert.Equal(t, map[string]string{"k": "default", "other": "x"}, strMap)
	assert.Equal(t, map[string]string{"k": "default"}, strMapOpt.Default)
}

func TestSetupFlag_CustomTypes(t *testing.T) {
	type myInt int
	type myBool bool
	type myFloat32 float32
	type myFloat64 float64
	var (
		i   myInt
		b   myBool
		f32 myFloat32
		f64 myFloat64
	)
	options := []ConfigOption{
		&PluginConfigOption[myInt]{Argument: "int", Env: "SDK_INT", Value: &i, Default: 1},
		&PluginConfigOption[myBool]{Argument: "bool", Env: "SDK_BOOL", Value: &b, Default: true},
		&PluginConfigOption[myFloat32]{Argument: "float32", Env: "SDK_FLOAT32", Value: &f32, Default: 1.5},
		&PluginConfigOption[myFloat64]{Argument: "float64", Env: "SDK_FLOAT64", Value: &f64, Default: 2.5},
	}
	check := func(wantInt myInt, wantBool myBool, want32 myFloat32, want64 myFloat64) {
		t.Helper()
		assert.Equal(t, wantInt, i)
		assert.Equal(t, wantBool, b)
		assert.Equal(t, want32, f32)
		assert.Equal(t, want64, f64)
	}
	envs := []string{"SDK_INT", "SDK_BOOL", "SDK_FLOAT32", "SDK_FLOAT64"}
	for _, env := range envs {
		t.Setenv(env, "")
	}

	cmd := setupFlags(t, options...)
	check(1, true, 1.5, 2.5)
	require.NoError(t, cmd.ParseFlags([]string{"--int=3", "--bool=false", "--float32=3.5", "--float64=4.5"}))
	check(3, false, 3.5, 4.5)

	for n, value := range []string{"5", "false", "5.5", "6.5"} {
		t.Setenv(envs[n], value)
	}
	setupFlags(t, options...)
	check(5, false, 5.5, 6.5)
}

type customString string

// pickyString rejects everything but "high" and "low"
type pickyString string

func (p *pickyString) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	if s != "high" && s != "low" {
		return errors.New("not a level")
	}
	*p = pickyString(s)
	return nil
}

func TestSetOptionValue_CustomString(t *testing.T) {
	for input, want := range map[string]string{
		"high":    "high",
		`"high"`:  "high",
		"123":     "123",
		"true":    "true",
		`{"a":1}`: `{"a":1}`,
		"<a&b>":   "<a&b>",
		"null":    "unchanged",
	} {
		plain, custom := "unchanged", customString("unchanged")
		assert.NoError(t, (&PluginConfigOption[string]{Value: &plain}).SetValue(input), input)
		assert.NoError(t, (&PluginConfigOption[customString]{Value: &custom}).SetValue(input), input)
		assert.Equal(t, want, plain, input)
		assert.Equal(t, customString(want), custom, input)
	}
}

func TestSetOptionValue_CustomStringAllowRestrict(t *testing.T) {
	var value customString
	allow := PluginConfigOption[customString]{Value: &value, Default: "low", Allow: []customString{"high"}}
	assert.NoError(t, allow.SetValue("high"))
	assert.NoError(t, allow.SetValue("low"))
	assert.ErrorContains(t, allow.SetValue("medium"), "not one of")

	restrict := PluginConfigOption[customString]{Value: &value, Restrict: []customString{"high"}}
	assert.NoError(t, restrict.SetValue("low"))
	assert.ErrorContains(t, restrict.SetValue("high"), "not allowed")
}

func TestSetOptionValue_CustomStringUnmarshaler(t *testing.T) {
	var value pickyString
	option := PluginConfigOption[pickyString]{Value: &value}
	assert.NoError(t, option.SetValue("high"))
	assert.Equal(t, pickyString("high"), value)
	assert.NoError(t, option.SetValue(`"low"`))
	assert.Equal(t, pickyString("low"), value)

	for _, input := range []string{"medium", `"medium"`, "123", "null-ish"} {
		assert.ErrorContains(t, option.SetValue(input), "invalid value for sensu.pickyString: "+input)
		assert.Equal(t, pickyString("low"), value)
	}

	option.Secret = true
	err := option.SetValue("hunter2")
	assert.EqualError(t, err, "invalid value for sensu.pickyString: [redacted]")
}

// notForbidden rejects empty text and "forbidden"
type notForbidden string

func (n *notForbidden) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	if s == "" || s == "forbidden" {
		return errors.New("forbidden")
	}
	*n = notForbidden(s)
	return nil
}

func TestSetOptionValue_CustomStringQuotedRejection(t *testing.T) {
	value := notForbidden("unchanged")
	option := PluginConfigOption[notForbidden]{Value: &value}
	for _, input := range []string{"forbidden", `"forbidden"`, "", `""`, ` "forbidden" `} {
		assert.Error(t, option.SetValue(input), input)
		assert.Equal(t, notForbidden("unchanged"), value, input)
	}
	assert.NoError(t, option.SetValue("fine"))
	assert.Equal(t, notForbidden("fine"), value)
}

func TestConfigurationOverrides_CustomString(t *testing.T) {
	var value customString
	options := []ConfigOption{&PluginConfigOption[customString]{Path: "level", Value: &value}}
	event := &corev2.Event{Check: &corev2.Check{ObjectMeta: corev2.ObjectMeta{Annotations: map[string]string{
		"ks/level": "high",
	}}}}

	assert.NoError(t, configurationOverrides(&PluginConfig{Keyspace: "ks"}, options, event, false))
	assert.Equal(t, customString("high"), value)
}

func TestSetOptionValue_CustomIntRejectsText(t *testing.T) {
	type myInt int
	var value myInt
	err := (&PluginConfigOption[myInt]{Value: &value}).SetValue("high")
	assert.EqualError(t, err, "invalid value for sensu.myInt: high")
	assert.Equal(t, myInt(0), value)
}
