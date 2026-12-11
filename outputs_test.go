package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"gotest.tools/v3/assert"
	"gotest.tools/v3/assert/cmp"

	"github.com/circleci-functions/toolkit/functionyaml"
	"github.com/circleci-functions/toolkit/sdk"
	"github.com/circleci-functions/toolkit/sdk/sdktest"
)

func TestSetOutputs(t *testing.T) {
	srv := sdktest.NewServer(t)
	assert.NilError(t, setOutputs(context.Background(), srv.Client(), "v22.11.0", "/home/circleci/.cache/setup-node/v22.11.0-linux-x64"))
	assert.Check(t, cmp.DeepEqual(srv.Outputs(), map[string]any{
		"version": "22.11.0",
		"path":    "/home/circleci/.cache/setup-node/v22.11.0-linux-x64",
	}))
}

func TestSetOutputsAreDeclared(t *testing.T) {
	srv := sdktest.NewServer(t)
	assert.NilError(t, setOutputs(context.Background(), srv.Client(), "v22.11.0", "/node"))

	declared := map[string]string{}
	for _, o := range outputs {
		declared[o.Name] = o.Type
	}
	for name := range srv.Outputs() {
		_, ok := declared[name]
		assert.Check(t, ok, "output %q is set but not declared", name)
	}
}

func TestSetOutputsRefusedByJob(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/step/output/set", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"error":"this step cannot set outputs"}`))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	assert.NilError(t, setOutputs(context.Background(), sdk.NewWithBaseURL(srv.URL), "v22.11.0", "/node"))
}

func TestOutputsAreValid(t *testing.T) {
	err := functionyaml.Validate(functionyaml.Descriptor{Name: "setup-node", Outputs: outputs})
	assert.NilError(t, err)
}

func TestSetOutput_OutputsUnavailable(t *testing.T) {
	srv := sdktest.NewServer(t)
	srv.RefuseOutputs()

	err := setOutput(context.Background(), srv.Client(), outputs[0].Name, "value")
	assert.NilError(t, err)
	assert.Check(t, cmp.Len(srv.Outputs(), 0))
}
