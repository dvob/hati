package main

import (
	"context"
	"fmt"

	"github.com/google/cel-go/cel"
	"github.com/google/cel-go/ext"
)

func newCELAuthorizer(celExpr string) (Authorizer, error) {
	env, err := cel.NewEnv(
		cel.Variable("project", cel.StringType),
		cel.Variable("permission", cel.StringType),
		cel.Variable("claims", cel.MapType(cel.StringType, cel.DynType)),
		ext.Strings(),
	)
	if err != nil {
		return nil, err
	}

	ast, iss := env.Compile(celExpr)
	if iss.Err() != nil {
		return nil, iss.Err()
	}

	prg, err := env.Program(ast)
	if err != nil {
		return nil, err
	}

	return func(_ context.Context, project string, permission Permission, claims map[string]any) (bool, error) {
		out, _, err := prg.Eval(map[string]any{
			"project":    project,
			"permission": permission,
			"claims":     claims,
		})
		if err != nil {
			return false, err
		}

		claimsValid, ok := out.Value().(bool)
		if !ok {
			return false, fmt.Errorf("no bool returned")

		}
		return claimsValid, nil

	}, nil
}
