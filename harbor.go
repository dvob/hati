package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/goharbor/go-client/pkg/harbor"
	"github.com/goharbor/go-client/pkg/sdk/v2.0/client/robot"
	"github.com/goharbor/go-client/pkg/sdk/v2.0/models"
)

type harborClient struct {
	client *harbor.ClientSet
}

func newHarborClient(baseURL string, username string, password string) (*harborClient, error) {
	cfg := &harbor.ClientSetConfig{
		URL:      baseURL,
		Username: username,
		Password: password,
	}

	cs, err := harbor.NewClientSet(cfg)
	if err != nil {
		return nil, err
	}
	return &harborClient{
		client: cs,
	}, nil
}

type RobotTokenRequest struct {
	Project     string
	Name        string
	Description string

	// Days until expiry
	Days       int64
	Permission Permission
}

type RobotTokenResponse struct {
	ID     int64
	Name   string
	Secret string
}

// IssueRobotToken issues a token with pull and push permissions.
func (h *harborClient) IssueRobotToken(ctx context.Context, req RobotTokenRequest) (*RobotTokenResponse, error) {
	robotClient := h.client.V2().Robot

	accessPermissionList := []*models.Access{
		{
			Action:   "pull",
			Resource: "repository",
		},
	}

	if req.Permission == PermissionPush {
		accessPermissionList = append(accessPermissionList, &models.Access{
			Action:   "push",
			Resource: "repository",
		})
	}

	// Define the robot account payload
	createParams := robot.NewCreateRobotParams().WithRobot(&models.RobotCreate{
		Name:        req.Name,
		Description: req.Description,
		Duration:    req.Days,
		Level:       "project",
		Permissions: []*models.RobotPermission{
			{
				Kind:      "project",
				Namespace: req.Project,
				Access:    accessPermissionList,
			},
		},
	})

	// Call API to create robot account
	resp, err := robotClient.CreateRobot(ctx, createParams)
	if err != nil {
		// unfortunately we can't easily get the HTTP status code from the error uneless we match each error type specifically like the uncommented code below
		type errResponse interface {
			GetPayload() *models.Errors
		}
		errRespons, ok := err.(errResponse)
		if ok {
			slog.Info("TODO")
			return nil, apiErrorsIntoError(errRespons.GetPayload())
		}

		switch err := err.(type) {
		case *robot.CreateRobotBadRequest:
			return nil, apiErrorsIntoError(err.Payload)
		case *robot.CreateRobotForbidden:
			return nil, apiErrorsIntoError(err.Payload)
		case *robot.CreateRobotInternalServerError:
			return nil, apiErrorsIntoError(err.Payload)
		case *robot.CreateRobotUnauthorized:
			return nil, apiErrorsIntoError(err.Payload)
		}
		return nil, err
	}

	return &RobotTokenResponse{
		ID:     resp.Payload.ID,
		Name:   resp.Payload.Name,
		Secret: resp.Payload.Secret,
	}, nil
}

func apiErrorsIntoError(err *models.Errors) error {
	if err == nil {
		return nil
	}

	errs := make([]error, len(err.Errors))
	for i, e := range err.Errors {
		errs[i] = fmt.Errorf("%s: %s", e.Code, e.Message)
	}
	return errors.Join(errs...)
}
