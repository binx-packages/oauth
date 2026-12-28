# Contributing to oauth

Thanks for helping! oauth signs people in with Google, GitHub or a company's account. A mistake here lets the wrong person in, so the safe way is always the default.

## Reporting a problem or an idea

Questions and open-ended ideas go to the [discussions board](https://github.com/orgs/binx-lang/discussions), shared by every BinX repository. For a bug or a concrete change, use the issue forms: they ask for what's needed to act on it (the smallest program that shows it, with keys and tokens made for it and never ones in use, `binx --version`, your system). Search the issues first; it may already be there. A security problem (a token accepted that shouldn't be, a crash or a hang on hostile input, a limit that doesn't hold) goes to GitHub's private [Report a vulnerability](https://github.com/binx-packages/oauth/security/advisories/new) form, never a public issue.

## Pull requests

Every change comes with a test, and `./test.sh` passes: it requires every line of the package to run. Tests never reach the internet: the provider they ask is `tests/sso.bx`. A protection comes with a test that does what the attacker does. `interop/run.sh` tries the package with a real Dex and a real Keycloak, and needs Docker. A new fixed number (a time, a size) comes with a setting. How a signature is checked belongs to the [jwt](https://github.com/binx-packages/jwt) package, and fetching keys to [jwks](https://github.com/binx-packages/jwks).

A new provider is one file in `providers/`, one function in `oauth.bx`, one case in `oauth.Site`, one test in `tests/providers_test.bx` with the answers its documentation shows, and one line in the README with the date you read that documentation. The scopes people use most go in `oauth.Scope` and `grants/scopes.bx`. Whatever has a known set of values is an enum, never a text to remember. Never put a real token, code or secret in an issue or a test. Format with `binx fmt`, and say what changed in the README.

For anything bigger than a fix, open an issue first. One pull request per change.

Everything else (how to behave, what makes a good change) is in the [BinX contributing guide](https://github.com/binx-lang/compiler/blob/main/CONTRIBUTING.md).

## License of contributions

This repository is licensed under the [Apache License, Version 2.0](LICENSE). By sending a pull request, you agree that your contribution is licensed the same way (section 5 of the license), including its patent grant. Only send code you wrote yourself, or code whose license allows it.
