# flint Constitution

<!--
SYNC IMPACT REPORT
Version: 1.0.0 -> 1.0.1 (shell-state clarification)
Modified principles: I. Shell-Aware User Experience
Added sections: none
Removed sections: none
Deferred items: none
-->

## Core Principles

### I. Shell-Aware User Experience

flint MUST make the common authentication workflow direct and understandable. User-facing commands MUST state whether they affect the current shell, print credentials, or run an isolated command. A command MUST NOT claim that it changed a parent shell without shell cooperation. A shell wrapper MUST test its own output terminal before it captures output. The binary MUST NOT infer shell integration from its stdout terminal state.

### II. Secret Safety

Tokens, credential secrets, and session secrets MUST stay out of logs, diagnostic output, test fixtures, documentation assets, and shell history. Commands MUST write secrets only to their documented destination. Documentation and tests MUST use synthetic credentials.

### III. Local Token Derivation and Isolation

flint MUST derive short-term tokens locally through SigV4 presigning. AWS SDK use MUST stay inside `internal/awsconf`. Signing and token parsing MUST stay inside `internal/token`. Business logic MUST remain testable without live AWS access or a real terminal.

### IV. Stable Command Contracts

Output modes, exit codes, region locking, duration limits, and child-process exit propagation are user-facing contracts. Changes MUST be explicit, tested, and documented. Until the project reaches a stable release, a clean interface change is acceptable when the specification excludes compatibility aliases.

### V. Small, Verified Changes

Changes MUST reuse existing package boundaries and patterns. Each behavior change MUST have focused tests. Formatting, vetting, linting, race-enabled tests, and build checks MUST pass before delivery. Error messages MUST explain the failure and give the next useful action.

## Security and Compatibility Constraints

- `AWS_BEARER_TOKEN_BEDROCK` is the environment variable consumed by the Bedrock CLI and SDKs.
- Tokens are region-locked and cannot be refreshed. Expiry behavior MUST remain the earlier of the requested duration and the credential lifetime.
- Shell integration MUST NOT mint a token at shell startup.
- Shell integration MUST evaluate only successful authentication output. Failure and cancellation output MUST NOT reach `eval`.
- Documentation examples MUST NOT expose real account identifiers, credentials, or tokens.

## Development Workflow

- Use Spec Kit for feature specifications, plans, tasks, and implementation tracking.
- Use Conventional Commits so release notes can be generated.
- Run `task ci` before a pull request, or run the equivalent formatting, vet, lint, test, and build commands.
- Add tests with each behavior change. Integration tests MUST use fake credential resolvers and isolated files or processes.
- Keep README guidance focused on user outcomes. Put detailed reference material on the documentation site.

## Governance

This constitution supersedes conflicting project practices. Amendments require a documented rationale, a semantic version change, and updates to affected templates or guidance. Feature plans MUST pass a constitution check before research and again after design. Reviewers MUST reject changes that violate secret safety, shell-state truthfulness, or package isolation.

**Version**: 1.0.1 | **Ratified**: 2026-12-02 | **Last Amended**: 2026-12-02