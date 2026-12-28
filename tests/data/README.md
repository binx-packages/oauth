# Test data

`discovery/` holds what each provider says of itself at `/.well-known/openid-configuration`, as it was on 2026-12-27. These pages are public, and the tests read them so that a wrong name or address in the package shows. To fetch one again:

```sh
curl https://accounts.google.com/.well-known/openid-configuration > discovery/google.json
```

`id_tokens.txt` holds a thousand random ID tokens, each with what go-oidc 3.22.0 says of it, and on the first line the keys that signed them. To make others:

```sh
cd ../../tools/golden-go
go run . 1000 7 > ../../tests/data/id_tokens.txt
```

`openid_core.txt` holds the key and two ID tokens of the examples of OpenID Connect Core 1.0 (appendix A).
