# Changelog

## [v0.6.3](https://github.com/k1LoW/gh-subtitle/compare/v0.6.2...v0.6.3) - 2026-12-16

### Other Changes
- fix: ignore gh stderr output when parsing gh results by @k1LoW in https://github.com/k1LoW/gh-subtitle/pull/57

## [v0.6.2](https://github.com/k1LoW/gh-subtitle/compare/v0.6.1...v0.6.2) - 2026-11-30

### Other Changes
- fix: change default model to copilot:auto and list available models on failure by @k1LoW in https://github.com/k1LoW/gh-subtitle/pull/54

## [v0.6.1](https://github.com/k1LoW/gh-subtitle/compare/v0.6.0...v0.6.1) - 2026-11-27

### Other Changes
- fix: run the Copilot CLI found on PATH by @k1LoW in https://github.com/k1LoW/gh-subtitle/pull/51

## [v0.6.0](https://github.com/k1LoW/gh-subtitle/compare/v0.5.2...v0.6.0) - 2026-11-27

### Breaking Changes 🛠
- fix: rename --body-only to --skip-comments by @k1LoW in https://github.com/k1LoW/gh-subtitle/pull/49
### New Features 🎉
- feat: accept COPILOT_GITHUB_TOKEN for Copilot requests by @k1LoW in https://github.com/k1LoW/gh-subtitle/pull/50
### Dependency Updates ⬆️
- chore(deps): bump github.com/github/copilot-sdk/go from 1.0.34 to 1.0.35 in the dependencies group by @dependabot[bot] in https://github.com/k1LoW/gh-subtitle/pull/44
### Other Changes
- fix: strip a markdown code fence around the translation response by @k1LoW in https://github.com/k1LoW/gh-subtitle/pull/47
- fix: disable agent tools and deny permission requests in the translator by @k1LoW in https://github.com/k1LoW/gh-subtitle/pull/48

## [v0.5.2](https://github.com/k1LoW/gh-subtitle/compare/v0.5.1...v0.5.2) - 2026-11-18

### Dependency Updates ⬆️
- chore(deps): bump github.com/github/copilot-sdk/go from 1.0.2 to 1.0.26 in the dependencies group by @dependabot[bot] in https://github.com/k1LoW/gh-subtitle/pull/39
- chore(deps): bump github.com/github/copilot-sdk/go from 1.0.26 to 1.0.28 in the dependencies group by @dependabot[bot] in https://github.com/k1LoW/gh-subtitle/pull/41
- chore(deps): bump go.opentelemetry.io/otel/trace from 1.35.0 to 1.47.0 by @dependabot[bot] in https://github.com/k1LoW/gh-subtitle/pull/43
- chore(deps): bump github.com/github/copilot-sdk/go from 1.0.28 to 1.0.34 in the dependencies group across 1 directory by @dependabot[bot] in https://github.com/k1LoW/gh-subtitle/pull/42

## [v0.5.1](https://github.com/k1LoW/gh-subtitle/compare/v0.5.0...v0.5.1) - 2026-10-22

### Dependency Updates ⬆️
- chore(deps): bump the dependencies group across 1 directory with 2 updates by @dependabot[bot] in https://github.com/k1LoW/gh-subtitle/pull/34
- chore(deps): bump github.com/github/copilot-sdk/go from 1.0.1 to 1.0.2 in the dependencies group by @dependabot[bot] in https://github.com/k1LoW/gh-subtitle/pull/33
### Other Changes
- ci: generate CREDITS with gocredits v1.0.0 from a make target by @k1LoW in https://github.com/k1LoW/gh-subtitle/pull/35
- fix: use the Responses API for the official OpenAI endpoint in BYOK mode by @k1LoW in https://github.com/k1LoW/gh-subtitle/pull/38

## [v0.5.0](https://github.com/k1LoW/gh-subtitle/compare/v0.4.8...v0.5.0) - 2026-06-17

### Breaking Changes 🛠
- fix: change default model to copilot:gpt-5-mini by @k1LoW in https://github.com/k1LoW/gh-subtitle/pull/30

## [v0.4.8](https://github.com/k1LoW/gh-subtitle/compare/v0.4.7...v0.4.8) - 2026-06-11

### Dependency Updates ⬆️
- chore(deps): bump github.com/github/copilot-sdk/go from 0.2.2 to 0.3.0 in the dependencies group by @dependabot[bot] in https://github.com/k1LoW/gh-subtitle/pull/26
- chore(deps): bump github.com/github/copilot-sdk/go from 0.3.0 to 1.0.0 in the dependencies group by @dependabot[bot] in https://github.com/k1LoW/gh-subtitle/pull/28
- chore(deps): bump github.com/github/copilot-sdk/go from 1.0.0 to 1.0.1 in the dependencies group by @dependabot[bot] in https://github.com/k1LoW/gh-subtitle/pull/29

## [v0.4.7](https://github.com/k1LoW/gh-subtitle/compare/v0.4.6...v0.4.7) - 2026-04-15
### Dependency Updates ⬆️
- chore(deps): bump github.com/github/copilot-sdk/go from 0.2.0 to 0.2.1 in the dependencies group by @dependabot[bot] in https://github.com/k1LoW/gh-subtitle/pull/22
- chore(deps): bump softprops/action-gh-release from 2 to 3 in the dependencies group by @dependabot[bot] in https://github.com/k1LoW/gh-subtitle/pull/24
- chore(deps): bump github.com/github/copilot-sdk/go from 0.2.1 to 0.2.2 in the dependencies group by @dependabot[bot] in https://github.com/k1LoW/gh-subtitle/pull/25

## [v0.4.6](https://github.com/k1LoW/gh-subtitle/compare/v0.4.5...v0.4.6) - 2026-04-07
### Other Changes
- fix: prevent title duplication when translation matches original by @k1LoW in https://github.com/k1LoW/gh-subtitle/pull/20

## [v0.4.5](https://github.com/k1LoW/gh-subtitle/compare/v0.4.4...v0.4.5) - 2026-03-26
### Dependency Updates ⬆️
- chore(deps): bump github.com/github/copilot-sdk/go from 0.1.32 to 0.2.0 in the dependencies group by @dependabot[bot] in https://github.com/k1LoW/gh-subtitle/pull/17
### Other Changes
- fix: improve translation prompt to detect language by grammar, not vocabulary by @k1LoW in https://github.com/k1LoW/gh-subtitle/pull/19

## [v0.4.4](https://github.com/k1LoW/gh-subtitle/compare/v0.4.3...v0.4.4) - 2026-03-25

## [v0.4.3](https://github.com/k1LoW/gh-subtitle/compare/v0.4.2...v0.4.3) - 2026-03-24
### Other Changes
- fix: improve translation prompt for titles with mixed technical terms by @k1LoW in https://github.com/k1LoW/gh-subtitle/pull/14

## [v0.4.2](https://github.com/k1LoW/gh-subtitle/compare/v0.4.1...v0.4.2) - 2026-03-24
### New Features 🎉
- fix: improve source language detection for mixed-language content by @k1LoW in https://github.com/k1LoW/gh-subtitle/pull/12

## [v0.4.1](https://github.com/k1LoW/gh-subtitle/compare/v0.4.0...v0.4.1) - 2026-03-24
### New Features 🎉
- fix: accept GH_TOKEN env var for Copilot SDK token resolution by @k1LoW in https://github.com/k1LoW/gh-subtitle/pull/10

## [v0.4.0](https://github.com/k1LoW/gh-subtitle/compare/v0.3.0...v0.4.0) - 2026-03-23
### Breaking Changes 🛠
- feat: add title translation support by @k1LoW in https://github.com/k1LoW/gh-subtitle/pull/8

## [v0.3.0](https://github.com/k1LoW/gh-subtitle/compare/v0.2.0...v0.3.0) - 2026-03-23
### Breaking Changes 🛠
- feat: add BYOK (Bring Your Own Key) mode for external LLM providers by @k1LoW in https://github.com/k1LoW/gh-subtitle/pull/7

## [v0.2.0](https://github.com/k1LoW/gh-subtitle/compare/v0.1.0...v0.2.0) - 2026-03-19
### New Features 🎉
- feat: improve translation block format with globe icon header by @k1LoW in https://github.com/k1LoW/gh-subtitle/pull/5

## [v0.1.0](https://github.com/k1LoW/gh-subtitle/commits/v0.1.0) - 2026-03-19
### Other Changes
- fix: fix duplicate translations, non-editable comments, and UI improvements by @k1LoW in https://github.com/k1LoW/gh-subtitle/pull/2
- Release for v0.1.0 by @github-actions[bot] in https://github.com/k1LoW/gh-subtitle/pull/1

## [v0.1.0](https://github.com/k1LoW/gh-subtitle/commits/v0.1.0) - 2026-03-19
### Other Changes
- fix: fix duplicate translations, non-editable comments, and UI improvements by @k1LoW in https://github.com/k1LoW/gh-subtitle/pull/2
