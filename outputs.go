package main

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/circleci-functions/toolkit/functionyaml"
	"github.com/circleci-functions/toolkit/sdk"
)

// outputs are the values the install command hands to later steps in the job,
// read with ${{ steps.<id>.outputs.<name> }}.
var outputs = []functionyaml.Output{
	{Name: "version", Type: "string", Description: "The exact Node.js version that was installed, such as 22.11.0, without a v prefix. Unlike the version spec asked for, it is never a range or an lts/ alias."},
	{Name: "path", Type: "string", Description: "The root directory of the Node.js install. `node` is in its `bin` subdirectory; on Windows `node.exe` is directly in it."},
}

// setOutputs sets the outputs of an install of version, a release version such
// as v22.11.0, unpacked at root. A run outside a job is not an error.
func setOutputs(ctx context.Context, client *sdk.Client, version, root string) error {
	if err := setOutput(ctx, client, "version", strings.TrimPrefix(version, "v")); err != nil {
		return err
	}
	return setOutput(ctx, client, "path", root)
}

func setOutput(ctx context.Context, client *sdk.Client, name string, value any) error {
	err := client.SetOutput(ctx, name, value)
	if err != nil && !errors.Is(err, sdk.ErrNoServer) && !errors.Is(err, sdk.ErrOutputsUnavailable) {
		return fmt.Errorf("set output %s: %w", name, err)
	}
	return nil
}
