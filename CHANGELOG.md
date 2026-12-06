# Changelog

## [6.1.0](https://github.com/roadrunner-server/status/compare/v6.0.1...v6.1.0) (2026-12-06)


### Features

* support multiple listen addresses in status plugin ([#174](https://github.com/roadrunner-server/status/issues/174)) ([5c39627](https://github.com/roadrunner-server/status/commit/5c396278411126d1177ff8de0bfd124825016a78))

## 6.0.1 (2026-12-01)

### 🎯 Core

- 🐛 **Status responses**: Return the configured `unavailable_status_code` consistently across health and readiness handlers when a plugin errors, returns nil, is nil, or matches no `?plugin=` query, and write response headers once. See [PR #168](https://github.com/roadrunner-server/status/pull/168) and [roadrunner#2403](https://github.com/roadrunner-server/roadrunner/issues/2403).
- ✨ **JSON v2**: Migrate status JSON encoding to `encoding/json/v2` while allowing invalid UTF-8 in plugin error messages. See [PR #166](https://github.com/roadrunner-server/status/pull/166).
- 📦 **Dependencies**: Update `github.com/roadrunner-server/api-go/v6` to `v6.1.0`, `github.com/roadrunner-server/api-plugins/v6` to `v6.0.0`, `github.com/roadrunner-server/endure/v2` to `v2.7.2`, `github.com/roadrunner-server/errors` to `v1.6.0`, `go.yaml.in/yaml/v3` to `v3.0.6`, and the Go toolchain in `go.mod`, `tests/go.mod`, and `go.work` to `go1.27.4`.
