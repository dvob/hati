package main

import "context"

type Permission string

const (
	PermissionPush Permission = "push"
	PermissionPull Permission = "pull"
)

type Authorizer func(ctx context.Context, project string, permission Permission, claims map[string]any) (bool, error)

func NewAuthorizerChain(authorizers []Authorizer) Authorizer {
	return func(ctx context.Context, project string, permission Permission, claims map[string]any) (bool, error) {
		for _, authorizer := range authorizers {
			ok, err := authorizer(ctx, project, permission, claims)
			if err != nil {
				return false, err
			}
			if !ok {
				return false, nil
			}
		}
		return true, nil
	}
}
