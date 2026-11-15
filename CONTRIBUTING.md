# Contributing

## Commit convention

This repo uses [Conventional Commits](https://www.conventionalcommits.org/). PRs are squash-merged, so **the PR title becomes the commit message** and is checked by CI.

```
<type>(optional scope): <description>
```

| Type                                                        | Effect on the next release              |
| ----------------------------------------------------------- | --------------------------------------- |
| `feat`                                                      | minor bump                              |
| `fix`, `perf`                                               | patch bump                              |
| `feat!` / `BREAKING CHANGE:` footer                         | minor bump while `0.x`, major after 1.0 |
| `docs`, `chore`, `ci`, `test`, `refactor`, `build`, `style` | no release by themselves                |

## Releases

[release-please](https://github.com/googleapis/release-please) keeps a release PR open on `main` with the changelog and version bump. Merging it tags the release and publishes the Docker image to `ghcr.io/<owner>/skipbo` with semver tags (`X.Y.Z`, `X.Y`, `latest`).

Checks do not run automatically on PRs created by `GITHUB_TOKEN`. If that blocks you, close and reopen the release PR, or configure a PAT for release-please.

## Development

See the [README](README.md).
