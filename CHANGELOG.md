# Changelog
All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](http://keepachangelog.com/en/1.0.0/)
and this project adheres to [Semantic
Versioning](http://semver.org/spec/v2.0.0.html).

## Unreleased

### Changed
- Requires Go 1.27.4 or newer. Build plugins with Go 1.27.5 or newer, which fixes
  standard library vulnerabilities present in 1.27.4.
- Upgraded dependencies to align with sensu-go 6.x, including
  github.com/sensu/core/v2 v2.21.9 and golang.org/x/net v0.65.0, which fixes
  known vulnerabilities reachable through the httpclient package.
- Upgraded github.com/prometheus/common to v0.75.0. Metric and label names that
  are not valid in the Prometheus text format are now escaped by ToProm, e.g.
  cpu.usage-idle becomes cpu_usage_idle. Previously the output was unparseable.
- CI now runs on pull requests and includes go vet and govulncheck.

### Fixed
- Checks with invalid arguments, and plugins with invalid option definitions,
  now exit non-zero instead of reporting success. Checks that were wrongly OK
  may start alerting.
- Values of secret options are redacted from annotation override logs and
  validation errors.
- Map options no longer treat a key missing from Restrict or Allow as if it were
  listed with a zero value.
- Slice and map options no longer ignore their Default for []bool, []float32,
  []float64, map[string]int and map[string]int64.
- Annotation overrides no longer modify the Default of slice and map options,
  which could let a value outside Allow pass validation.
- Options with custom bool, integer and float types no longer panic at startup.
- Options with custom string types accept annotation values that are not JSON
  quoted.
- EventSummaryWithTrim trims multibyte output by characters instead of
  panicking or adding NUL bytes.
- GetCACertificate accepts PEM encoded certificates as well as DER.
- PostResource posts to the collection path, as sensu-go requires, for
  resources other than events.
- HTTP clients with a custom CA or skip-verify now honour HTTP_PROXY,
  HTTPS_PROXY and NO_PROXY, and keep the default timeouts.

## [0.19.0] - 2024-02-27

### Added
- Add toJSON func to templates.

## [0.18.0] - 2023-02-08

### Changed
- Make use of the github.com/sensu/core module.

## [0.17.0] - 2023-02-07

### Breaking
- Moved from github.com/sensu/sensu-go/api/core/v2 to github.com/sensu/core/v2.
This breaks all existing consumers of the library. Luckily, the fix is simple.
Just replace all core/v2 imports with the new library at github.com/sensu/core.
Doing this saves Go from needing to deal with the entirety of sensu-go, and
will be beneficial to library users long-term by speeding up builds.

### Changed
- Upgraded sensu-licensing to the newest version.

## [0.16.0] - 2022-05-17

### Changed
- Requires Go 1.18.x
- Argument parsing now makes use of Go generics
- Refactor to use sensu-go/api/core/v2  go module instead of ensu-go/types for resource type definitions

### Added
- Add support for string slice and string map argument types
- Added support for custom types ( such as enums ) to argument handling

### Deprecated
- GoCheck Deprecated: use Check
- NewGoCheck Deprecated: use NewCheck
- GoHandler Deprecated: use Handler instead.
- NewGoHandler Deprecated: use NewHandler
- NewEnterpriseGoHandler Deprecated: use NewEnterpriseHandler
- GoMutator Deprecated: use Mutator
- NewGoMutator Deprecated: use NewMutator

## [0.15.0] - 2022-02-17
### Changed
- Removed aws specific functionality, that will now exist as part of cloudwatch plugin

### Added
- Add ToProm function for sensu corev2 metric points

### Fixed
- CLI usage is no longer displayed when business logic execution fails.


## [0.14.1] - 2021-09-10
### Fixed
- Fix for annotation override output polluting check output

## [0.14.0] - 2021-08-09
### Added
- Added new aws sub-package to facilite aws service plugin development

## [0.13.1] - 2021-04-23
### Fixed
- Fix internal module references to use sensu/sensu-plugin-sdk  

## [0.13.0] - 2021-04-22
### Changed
- Plugin options using annotation paths will now look for downcased annotation key path as well as uncased path to fix a cornercase associated annotations provied as part of agent config file being automatically downcased.
- Update module to refer to sensu/sensu-plugin-sdk to reflect repository transfer into sensu github org

## [0.12.0] - 2021-03-18

### Added
Added new Hostname templating function.

## [0.11.0] - 2020-10-30
### Added
- Added support for event ID attribute
- Added new UUIDFromBytes templating function.

## [0.10.0] - 2020-10-07

### Added
Added UnixTime func to template expansion. See README for details.

## [0.9.0] - 2020-10-07

### Fixed
- Fix checks that use stdin, do not validate stdin json as event for check plugins

### Added
- Bump api/core/v2 version to 2.3.0 (adds support for new output_metric_format)

## [0.8.0] - 2020-08-14

### Added
- Added support for to designated PluginConfigOptions as Secret. If Secret, the default value for the argument will not be displayed in the usage message. This prevents sensitive values stored in envvars from leaking into the usage message.

### Fixed
- Do not create commandline flag unless Argument is set for PluginConfigOption

## [0.7.0] - 2020-06-03

### Added
- Added support to require a valid Sensu license file to execute enterprise handlers.

### Changed
- Updated go version from 1.12 to 1.13 in the mod file.
- Migrated TravisCI to Github Actions.
- Use go modules where appropriate for dependencies.

## [0.6.0] - 2020-02-06

### Added
- Added helpers for TLS configuration.

### Fixed
- Logs an error if the plugin fails to initialize.
- Prevent duplicated error messages fix the formatting.
- Fixed a bug that could result in a panic when CA certificate is specified.

## [0.5.0] - 2020-02-05

### Added
- Added package httpclient.
- Added documentation to a few packages.
- Added package version.

### Fixed
- Fixed a panic that could occur on nil checks or entities.
- Cleaned up argument parsing.

### Removed
- Removed package http.
