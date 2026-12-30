package sensu

import (
	"errors"
	"fmt"
	"io/ioutil"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"

	corev2 "github.com/sensu/core/v2"
	"github.com/spf13/viper"
)

type checkValues struct {
	arg1 string
	arg2 uint64
	arg3 bool
}

var (
	defaultCheckConfig = PluginConfig{
		Name:     "TestHandler",
		Short:    "Short Description",
		Timeout:  10,
		Keyspace: "sensu.io/plugins/segp/config",
	}

	checkOption1 = stringOpt
	checkOption2 = uint64Opt
	checkOption3 = boolOpt
)

func TestNewGoCheck(t *testing.T) {
	values := &checkValues{}
	options := getCheckOptions(values)
	goCheck := NewGoCheck(&defaultCheckConfig, options, func(_ *corev2.Event) (int, error) {
		return 0, nil
	}, func(_ *corev2.Event) (int, error) {
		return 0, nil
	}, false)

	assert.NotNil(t, goCheck)
	assert.NotNil(t, goCheck.framework.options)
	assert.Equal(t, options, goCheck.framework.options)
	assert.NotNil(t, goCheck.framework.config)
	assert.Equal(t, &defaultHandlerConfig, goCheck.framework.config)
	assert.NotNil(t, goCheck.validationFunction)
	assert.NotNil(t, goCheck.executeFunction)
	assert.Nil(t, goCheck.framework.GetStdinEvent())
	assert.Equal(t, os.Stdin, goCheck.framework.eventReader)
}

func getCheckOptions(values *checkValues) []ConfigOption {
	option1 := checkOption1
	option2 := checkOption2
	option3 := checkOption3
	if values != nil {
		option1.Value = &values.arg1
		option2.Value = &values.arg2
		option3.Value = &values.arg3
	} else {
		option1.Value = nil
		option2.Value = nil
		option3.Value = nil
	}
	return []ConfigOption{&option1, &option2, &option3}
}

// executeCheck runs a check and returns its exit status, how often the execute
// function ran, and what was logged as errors.
func executeCheck(t *testing.T, options []ConfigOption, args []string) (int, int, []string) {
	t.Helper()
	viper.Reset()

	var calls, exitStatus int
	var errorLog []string
	check := NewCheck(&defaultCheckConfig, options,
		func(*corev2.Event) (int, error) { return 0, nil },
		func(*corev2.Event) (int, error) {
			calls++
			return CheckStateOK, errors.New("boom")
		}, false)

	if check.framework.cmd != nil {
		check.framework.cmd.SetArgs(args)
		check.framework.cmd.SetOut(ioutil.Discard)
		check.framework.cmd.SetErr(ioutil.Discard)
	}
	check.framework.exitFunction = func(i int) { exitStatus = i }
	check.framework.errorLogFunction = func(format string, a ...interface{}) {
		errorLog = append(errorLog, fmt.Sprintf(format, a...))
	}
	check.Execute()

	return exitStatus, calls, errorLog
}

func TestCheckExecute_InvalidArguments(t *testing.T) {
	for _, args := range [][]string{{"--no-such-flag"}, {"stray"}, {"--uint64", "abc"}, {"version", "--no-such-flag"}} {
		status, calls, errorLog := executeCheck(t, getCheckOptions(&checkValues{}), args)
		assert.Equal(t, 1, status, "args %v", args)
		assert.Equal(t, 0, calls, "args %v", args)
		assert.Len(t, errorLog, 1, "args %v", args)
	}
}

func TestCheckExecute_ExitStatusUnchanged(t *testing.T) {
	// a check's own status wins, even when it returns 0 with an error
	status, calls, errorLog := executeCheck(t, getCheckOptions(&checkValues{}), []string{})
	assert.Equal(t, 0, status)
	assert.Equal(t, 1, calls)
	assert.Len(t, errorLog, 1)

	for _, args := range [][]string{{"--help"}, {"version"}} {
		status, calls, errorLog = executeCheck(t, getCheckOptions(&checkValues{}), args)
		assert.Equal(t, 0, status, "args %v", args)
		assert.Equal(t, 0, calls, "args %v", args)
		assert.Empty(t, errorLog, "args %v", args)
	}
}

func TestCheckExecute_InitError(t *testing.T) {
	type unsupported string
	var value []unsupported
	options := []ConfigOption{&SlicePluginConfigOption[unsupported]{Argument: "unsupported", Value: &value}}

	status, calls, errorLog := executeCheck(t, options, []string{})
	assert.Equal(t, 1, status)
	assert.Equal(t, 0, calls)
	if assert.Len(t, errorLog, 1) {
		assert.Contains(t, errorLog[0], "unknown value type")
	}
}
