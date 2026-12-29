# Changelog

## 6.1.1 (2026-12-29)

### 🎯 Core

- 📦 **Dependencies and tests**: Update `github.com/roadrunner-server/endure/v2` to `v2.7.3`, `github.com/roadrunner-server/api-go/v6` to `v6.1.1`, the Go toolchain to `go1.27.5`, and update the busy-worker readiness test. See [PR #178](https://github.com/roadrunner-server/status/pull/178).

## 6.1.0 (2026-12-06)

### 🎯 Core

- ✨ **Multi-address binding**: Accept either a single listen address string or a list of addresses in `status.address` and serve health, readiness, and jobs handlers concurrently across all listeners. See [PR #174](https://github.com/roadrunner-server/status/pull/174) and [roadrunner#2448](https://github.com/roadrunner-server/roadrunner/issues/2448).
- 📦 **Dependencies**: Require `github.com/roadrunner-server/tcplisten` `v1.7.0`.

## 6.0.1 (2026-12-01)

### 🎯 Core

- 🐛 **Status responses**: Return the configured `unavailable_status_code` consistently across health and readiness handlers when a plugin errors, returns nil, is nil, or matches no `?plugin=` query, and write response headers once. See [PR #168](https://github.com/roadrunner-server/status/pull/168) and [roadrunner#2403](https://github.com/roadrunner-server/roadrunner/issues/2403).
- ✨ **JSON v2**: Migrate status JSON encoding to `encoding/json/v2` while allowing invalid UTF-8 in plugin error messages. See [PR #166](https://github.com/roadrunner-server/status/pull/166).
- 📦 **Dependencies**: Update `github.com/roadrunner-server/api-go/v6` to `v6.1.0`, `github.com/roadrunner-server/api-plugins/v6` to `v6.0.0`, `github.com/roadrunner-server/endure/v2` to `v2.7.2`, `github.com/roadrunner-server/errors` to `v1.6.0`, `go.yaml.in/yaml/v3` to `v3.0.6`, and the Go toolchain in `go.mod`, `tests/go.mod`, and `go.work` to `go1.27.4`.
