package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"math/rand"
	"net/http"
	"strings"

	"github.com/coreos/go-oidc"
)

func randomText(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyz"
	result := make([]byte, length)
	for i := range result {
		result[i] = charset[rand.Intn(len(charset))]
	}
	return string(result)
}

func newTokenIssuerHandler(verifier *oidc.IDTokenVerifier, harborClient *harborClient, authorizer Authorizer) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		bearerToken := r.Header.Get("Authorization")
		if bearerToken == "" {
			http.Error(w, "token missing", http.StatusUnauthorized)
			return
		}

		bearerToken, err := parseBearerToken(bearerToken)
		if err != nil {
			http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
			return
		}

		project := r.URL.Query().Get("project")
		if project == "" {
			http.Error(w, "project missing", http.StatusBadRequest)
			return
		}

		var permission = PermissionPull
		permissionRaw := r.URL.Query().Get("permission")
		if permissionRaw != "" {
			switch permissionRaw {
			case "pull":
				permission = PermissionPull
			case "push":
				permission = PermissionPush
			default:
				http.Error(w, "invalid permission requested", http.StatusBadRequest)
				return
			}
		}

		idToken, err := verifier.Verify(r.Context(), bearerToken)
		if err != nil {
			slog.InfoContext(r.Context(), "failed to verify token", "err", err)
			http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
			return
		}

		claims := map[string]any{}
		err = idToken.Claims(&claims)
		if err != nil {
			slog.InfoContext(r.Context(), "failed to parse token claims", "sub", idToken.Subject, "err", err)
			// we return the error information as we have authenticated the token
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		claimsOutput, _ := json.MarshalIndent(claims, "", "  ")
		slog.DebugContext(r.Context(), "claims obtained", "sub", idToken.Subject, "permission", permission, "project", project, "claims", string(claimsOutput))

		ok, err := authorizer(r.Context(), project, permission, claims)
		if err != nil {
			slog.ErrorContext(r.Context(), "failed to authorize claims", "sub", idToken.Subject, "permission", permission, "project", project, "err", err)
			http.Error(w, err.Error(), http.StatusForbidden)
			return
		}

		if !ok {
			http.Error(w, "not authorized", http.StatusForbidden)
			return
		}

		resp := struct {
			ID     int64  `json:"id,omitempty"`
			User   string `json:"user,omitempty"`
			Secret string `json:"secret,omitempty"`
			Error  string `json:"error,omitempty"`
		}{}

		nameSuffix := randomText(8)

		slog.InfoContext(r.Context(), "issue token", "sub", idToken.Subject, "permission", permission, "project", project)
		robotToken, err := harborClient.IssueRobotToken(r.Context(), RobotTokenRequest{
			Project:     project,
			Name:        "hati-" + nameSuffix,
			Description: fmt.Sprintf("Created by hati for sub=%s", idToken.Subject),
			Days:        1,
			Permission:  permission,
		})
		if err != nil {
			slog.ErrorContext(r.Context(), "failed to issue token", "err", err)
			w.WriteHeader(http.StatusInternalServerError)
			resp.Error = err.Error()
		} else {
			resp.ID = robotToken.ID
			resp.User = robotToken.Name
			resp.Secret = robotToken.Secret
		}

		// if client requests text/x-shellscript we return shell script
		acceptHeader := r.Header.Get("Accept")
		if strings.Contains(acceptHeader, "text/x-shellscript") {
			escape := func(str string) string { return strings.ReplaceAll(str, "'", `\'`) }
			str := &bytes.Buffer{}
			if resp.Error == "" {
				fmt.Fprintf(str, "hati_id='%d'\n", resp.ID)
				fmt.Fprintf(str, "hati_user='%s'\n", escape(resp.User))
				fmt.Fprintf(str, "hati_secret='%s'\n", escape(resp.Secret))
			} else {
				fmt.Fprintf(str, "hati_error='%s'\n", escape(resp.Error))
			}

			w.Header().Set("Content-Type", "text/x-shellscript")
			w.Write(str.Bytes())
			return
		}

		// return JSON
		out, err := json.Marshal(resp)
		if err != nil {
			slog.ErrorContext(r.Context(), "failed to marshal token", "err", err)
			http.Error(w, "failed to marshal token", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(out)
	})
}

func parseBearerToken(headerToken string) (string, error) {
	auth := strings.TrimSpace(headerToken)
	if auth == "" {
		return "", fmt.Errorf("invalid bearer token: empty")
	}
	authScheme, token, found := strings.Cut(auth, " ")
	if !found {
		return "", fmt.Errorf("invalid bearer token: no auth scheme")
	}

	token = strings.TrimSpace(token)

	if !strings.EqualFold(authScheme, "Bearer") {
		return "", fmt.Errorf("invalid bearer token: unexpected auth scheme")
	}

	return token, nil
}
