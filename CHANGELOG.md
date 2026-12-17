# Changelog

All notable changes to setup-node will be documented in this file. Each release's section is added
by its release PR (see [RELEASE.md](RELEASE.md)) and becomes its GitHub release notes.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.8.0] - 2026-12-17

### What's Changed
* Name the command and error code when the install fails by @mangyau in https://github.com/circleci-functions/setup-node/pull/50


**Full Changelog**: https://github.com/circleci-functions/setup-node/compare/v0.7.0...v0.8.0

## [0.7.0] - 2026-12-11

### What's Changed
* Fix the README by @stiyyagura0901 in https://github.com/circleci-functions/setup-node/pull/46
* Add step outputs for the installed version and path by @mangyau in https://github.com/circleci-functions/setup-node/pull/49


**Full Changelog**: https://github.com/circleci-functions/setup-node/compare/v0.6.0...v0.7.0

## [0.6.0] - 2026-11-23

### What's Changed
* Install and cache the package manager package.json pins by @stiyyagura0901 in https://github.com/circleci-functions/setup-node/pull/42
* Let the package cache fall back across package manager versions by @stiyyagura0901 in https://github.com/circleci-functions/setup-node/pull/43


**Full Changelog**: https://github.com/circleci-functions/setup-node/compare/v0.5.0...v0.6.0

## [0.5.0] - 2026-11-12

### What's Changed
* Stop passing a GitHub token to CI to download the toolkit by @stiyyagura0901 in https://github.com/circleci-functions/setup-node/pull/33
* Say to use setup-node instead of the circleci/node orb by @mangyau in https://github.com/circleci-functions/setup-node/pull/39
* Publish a pre-release from a branch with a pipeline parameter by @stiyyagura0901 in https://github.com/circleci-functions/setup-node/pull/40


**Full Changelog**: https://github.com/circleci-functions/setup-node/compare/v0.4.0...v0.5.0

## [0.4.0] - 2026-10-22

### What's Changed
* Update module golang.org/x/mod to v0.40.0 [SECURITY] by @renovate[bot] in https://github.com/circleci-functions/setup-node/pull/18
* Update toolkit to v0.3.0 by @stiyyagura0901 in https://github.com/circleci-functions/setup-node/pull/31
* Make install-packages cope with every package manager's cache and setup by @stiyyagura0901 in https://github.com/circleci-functions/setup-node/pull/29
* Lead the README with the functions block and fill its gaps by @stiyyagura0901 in https://github.com/circleci-functions/setup-node/pull/30

### New Contributors
* @renovate[bot] made their first contribution in https://github.com/circleci-functions/setup-node/pull/18

**Full Changelog**: https://github.com/circleci-functions/setup-node/compare/v0.3.0...v0.4.0

## [0.3.0] - 2026-10-13

### What's Changed
* Fix gaps in the install-packages cache key by @mangyau in https://github.com/circleci-functions/setup-node/pull/15
* Release by merging a release PR by @stiyyagura0901 in https://github.com/circleci-functions/setup-node/pull/16


**Full Changelog**: https://github.com/circleci-functions/setup-node/compare/v0.2.0...v0.3.0

## [0.2.0] - 2026-10-07

The last release made by pushing a tag, published as `v0.2.0-3eb81f6`. Earlier releases are in
the repo's [tags](https://github.com/circleci-functions/setup-node/tags).
