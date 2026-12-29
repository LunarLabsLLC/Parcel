# Security policy

## Report a vulnerability

Write to [hello@lunarlabs.dev](mailto:hello@lunarlabs.dev). Do not open a public issue or a pull request for it.

Include:

- What someone can do, and what they need first, such as an account, a role or a link
- The steps, or a short script, that show it
- The commit you tested, from `git rev-parse HEAD`
- Your setup: storage, PostgreSQL version, reverse proxy, and any setting that matters

Leave out passwords, keys and other people's files.

## Supported versions

Parcel is pre-1.0 and has no supported release yet. Fixes go to the `main` branch, so run its latest commit.

The [threat model](docs/security/threat-model.md) lists what Parcel defends against and what is still open. [Readiness](docs/readiness.md) shows which parts have had a security review.
