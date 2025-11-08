# hati
**HA**arbor **T**oken **I**ssuer allows to create short lived robot accounts by authenticating using JWT token.

This allows you to easily access harbor without configuring tokens.

```
hati -jwks-url https://gitlab.com/oauth/discovery/keys \
     -harbor-url https://your-harbor.com \
     -harbor-user admin \
     -harbor-password Harbor12345
```


# Examples
## GitLab
`.gitlab-ci.yml`
```
```

## GitHub
https://token.actions.githubusercontent.com/.well-known/jwks

`.github/workflows/main.yaml`
```
```

* access log incl. request id
* server parameters (timeouts)
* configurable authz

Links:
* GitLab
  * https://docs.gitlab.com/ci/yaml/#id_tokens
* GitHub
  * https://docs.github.com/en/actions/security-for-github-actions/security-hardening-your-deployments/about-security-hardening-with-openid-connect


https://github.com/goharbor/harbor/issues/21406

https://github.com/manhtukhang/vault-plugin-harbor


general idea of identity brokering aka dynamic credentials
