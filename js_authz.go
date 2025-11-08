package main

import (
	"context"
	"fmt"

	"github.com/robertkrimen/otto"
)

const isAuthorizedJSFunction = "isAuthorized"

// newJSAuthorizer expects a javascript containing a function
// isAuthorized(projectName, permission, claims) which returns a boolean to idicate wheter
// the request is allowed or denied.
func newJSAuthorizer(jsScript string) (Authorizer, error) {
	vm := otto.New()
	_, err := vm.Run(jsScript)
	if err != nil {
		return nil, err
	}
	_, err = vm.Get(isAuthorizedJSFunction)
	if err != nil {
		return nil, fmt.Errorf("function '%s' not found in javascript: %w", isAuthorizedJSFunction, err)
	}
	return func(_ context.Context, project string, permission Permission, claims map[string]any) (bool, error) {
		vm := vm.Copy()

		jsFunc, err := vm.Get(isAuthorizedJSFunction)
		if err != nil {
			// we never should land here but just be be sure
			return false, fmt.Errorf("function '%s' not found in javascript: %w", isAuthorizedJSFunction, err)
		}
		if !jsFunc.IsFunction() {
			return false, fmt.Errorf("'%s' is not a function in javascript", isAuthorizedJSFunction)
		}

		ottoClaims, err := vm.ToValue(claims)
		if err != nil {
			return false, fmt.Errorf("could not convert claims to JS value: %w", err)
		}

		result, err := jsFunc.Call(otto.NullValue(), project, string(permission), ottoClaims)
		if err != nil {
			return false, fmt.Errorf("javascript function '%s' execution error (%T): %w", isAuthorizedJSFunction, err, err)
		}

		if !result.IsBoolean() {
			return false, fmt.Errorf("javascript function '%s' did not return a boolean, got: %s", isAuthorizedJSFunction, result.Class())
		}

		return result.ToBoolean()
	}, nil
}
