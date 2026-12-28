# oauth

Signing in with Google, GitHub or a company's account, and calling APIs with the tokens they give, for [BinX](https://github.com/binx-lang/compiler). It's the client side of OAuth 2.0 and 2.1, and of OpenID Connect. If you know Laravel Socialite, you know this package: two routes and a few lines.

```sh
binx add github.com/binx-packages/oauth
binx allow oauth
binx allow jwks
```

`binx allow` lets a package use the network: this one to talk to the provider, and `jwks`, which it uses, to fetch the provider's public keys.

```binx
import env
import http
import oauth

fn signed_in(_req: http.Request, user: oauth.User) -> http.Response! {
  // Find or make the account of user.key(), open a session, then:
  print("{user.key()} {user.name} {user.email}")
  http.redirect(user.next)
}

fn main() -> ! {
  // GOOGLE_ID, GOOGLE_SECRET and GOOGLE_BACK, from the environment.
  let app = env.settings(oauth.App, "GOOGLE_")
  let google = oauth.google(app).key(env.get("APP_KEY") ?? "")

  // A setting that's wrong stops the program here.
  google.ready()
  http
    .routes()
    .get("/auth/google", google.redirect)
    .get("/auth/google/callback", google.callback(signed_in))
    .serve(8080)
}
```

- **15 providers by name**, each giving the same simple user, and any other from its address.
- **The safe way is the default.** The state, PKCE, the nonce and the ID token are always checked. You can't turn them off by mistake, and there's nothing to remember.
- **No sessions needed.** What must travel between the two requests goes in an encrypted cookie, or in your own storage.
- **Nothing to remember by heart.** Scopes, prompts, reasons: they're enums, so your editor offers them.
- **An address nobody checked isn't an address.** `user.email` is empty unless the provider says it's verified.
- **A token kept fresh**: 200 processes ask at the same moment, the provider is asked once.
- **A pretend provider** for your own tests, with no network.
- **Tried with real servers**, Dex and Keycloak, and compared with Go's `go-oidc` on a thousand random tokens.

## Contents

- [Two routes](#two-routes)
- [Who signed in](#who-signed-in)
- [Accounts, and the trap of the email address](#accounts-and-the-trap-of-the-email-address)
- [The providers](#the-providers)
- [Several providers](#several-providers)
- [Between the two requests](#between-the-two-requests)
- [When it goes wrong](#when-it-goes-wrong)
- [Asking for more](#asking-for-more)
- [Tokens](#tokens)
- [A token kept fresh](#a-token-kept-fresh)
- [Programs, devices and exchanges](#programs-devices-and-exchanges)
- [How the program proves who it is](#how-the-program-proves-who-it-is)
- [Signing out](#signing-out)
- [Testing your program](#testing-your-program)
- [Settings](#settings)
- [What can go wrong, attack by attack](#what-can-go-wrong-attack-by-attack)
- [Compared with Socialite, Go and Rust](#compared-with-socialite-go-and-rust)
- [Speed](#speed)
- [Limits](#limits)
- [Testing](#testing)

## Two routes

1. You register your program with the provider, on its website. It gives you a client id and a secret. You give it the **return address**, such as `https://shop.example/auth/google/callback`. The three together are an `oauth.App`.
2. `google.redirect` sends the visitor to the provider.
3. The provider sends them back to the return address with a code. `google.callback(signed_in)` checks everything, trades the code for tokens, reads the profile, and calls your function with a `User`.

**The three texts of an App** come from the environment, as above: `env.settings` stops the program and names each one that's missing. Or write them, always with their names:

```binx
fn shop(secret: String) -> oauth.Client {
  oauth.github(oauth.App(id: "Iv1.abc", secret: secret, back: "https://shop.example/auth/github/callback"))
}
```

Three texts are easy to put in each other's place. `ready()` notices it, and says so without showing any of the three, because one of them is the secret.

Make the client **once**, when the program starts: one process keeps the provider's addresses and keys. `google.ready()?` gets them at once, so that a wrong setting stops the program at the start and not at the first visitor. Leave it out if your program must start while the provider is down.

`.key(...)` takes the program's own key: 32 characters or more, made at random, kept with the other secrets. `oauth.new_key()` makes one. Every server of the same site needs the same key. To change it, name the new one first and the old one after: `.key(new).key(old)`.

**Going back to the page.** `/auth/google?next=/orders` brings the visitor to `/orders` after signing in, in `user.next`. Only a page of your own site is taken: for `https://evil.example`, `user.next` is `/`.

**Choosing the page yourself**, with a note that comes back in `user.note`. The visitor can't read the note or change it:

```binx
fn invited(google: oauth.Client, code: String) -> http.Response! {
  google.start("/welcome", "invitation {code}")
}
```

**A route of your own** in place of `callback`:

```binx
fn back(google: oauth.Client, req: http.Request) -> http.Response! {
  let user = google.user(req)
  google.forget(http.text("Bonjour {user.name}"))    // removes the cookie
}
```

**Without a web server**, for a program on somebody's computer: `begin` gives the address to open and a text to keep, and `finish` takes that text and what follows the `?` of the address they came back to.

```binx
fn by_hand(c: oauth.Client, answer: String) -> oauth.User! {
  let b = c.begin("/", "")
  print(b.address)
  c.finish(b.saved, answer)
}
```

## Who signed in

| `user.` | |
|---|---|
| `key()` | `"google:1137..."`: who this is. **Know people by this, and nothing else.** |
| `id` | The provider's id for the person. It never changes. |
| `name`, `nickname` | What they call themselves. `""` when the provider doesn't say. |
| `email` | Only an address the provider says it checked. `""` otherwise. |
| `claimed_email` | The address it gave, checked or not. Anybody can write anything there. |
| `email_verified()` | Whether `email` has one. |
| `picture` | An `https` address, or `""`. |
| `raw`, `read()` | Everything the provider said, as JSON text or as your own type: `let mine: Profile = user.read()?` |
| `tokens` | To [call the provider's API](#tokens). |
| `is_from(oauth.Google)` | Whether they signed in there. |
| `provider`, `next`, `note` | `"google"`, and what the sign-in was begun with. |

## Accounts, and the trap of the email address

Keep `user.key()` beside each account, in a table of its own: one person can have both Google and GitHub.

The trap: somebody has an account with `ana@example.com`. A stranger writes `ana@example.com` in a profile at another provider, and signs in with it. A program that looks accounts up by address gives them Ana's account.

This package gives you the address in `user.email` **only when the provider says it's verified**. So joining accounts by `user.email`, when it isn't empty, is safe as long as you trust every provider you added to check addresses. Never join by `claimed_email`.

- **Microsoft** and **Facebook** don't say whether an address is verified. `user.email` is empty and the address is in `claimed_email`. (Microsoft does say it when you add the optional claim `xms_edov` to your app, and then `email` has it.)
- **Google** checked the address when the account was made. Only for `@gmail.com` and for companies (the claim `hd`) is Google in charge of it.
- An address can change hands. `user.key()` can't.

[examples/shop.bx](examples/shop.bx) does all this with SQLite: accounts, sign-ins, sessions.

## The providers

| | Made with | Verified email | Documentation read on | Notes |
|---|---|---|---|---|
| Google | `oauth.google(app)` | yes | [2026-12-27](https://developers.google.com/identity/openid-connect/openid-connect) |  |
| GitHub | `oauth.github(app)` | yes | [2026-12-27](https://docs.github.com/en/apps/oauth-apps/building-oauth-apps/authorizing-oauth-apps) | a company's own: `oauth.github_at(address, app)` |
| Microsoft | `oauth.microsoft(accounts, app)` | not said | [2026-12-27](https://learn.microsoft.com/en-us/entra/identity-platform/v2-protocols-oidc) | `accounts`: see below |
| Apple | `oauth.apple(apple_app)` | yes | [2026-12-27](https://developer.apple.com/documentation/signinwithapplerestapi) | see below |
| Facebook | `oauth.facebook(app)` | not said | [2026-12-27](https://developers.facebook.com/docs/facebook-login/guides/advanced/manual-flow) | version 27 of its API. Another one: `oauth.facebook_with("v26.0", app)` |
| GitLab | `oauth.gitlab(app)` | yes | [2026-12-27](https://docs.gitlab.com/integration/openid_connect_provider/) | a company's own: `oauth.gitlab_at(address, app)` |
| LinkedIn | `oauth.linkedin(app)` | yes | [2026-12-27](https://learn.microsoft.com/en-us/linkedin/consumer/integrations/self-serve/sign-in-with-linkedin-v2) |  |
| Slack | `oauth.slack(app)` | yes | [2026-12-27](https://docs.slack.dev/authentication/sign-in-with-slack/) | for signing in only: Slack refuses other scopes beside these |
| Discord | `oauth.discord(app)` | yes | [2026-12-27](https://docs.discord.com/developers/topics/oauth2) |  |
| Bitbucket | `oauth.bitbucket(app)` | yes | [2026-12-27](https://support.atlassian.com/bitbucket-cloud/docs/use-oauth-on-bitbucket-cloud/) | choose "account" and "email" for your app there, or its page refuses |
| X | `oauth.x(app)` | yes | [2026-12-27](https://docs.x.com/fundamentals/authentication/oauth-2-0/authorization-code) | the email only when your app there may ask for it |
| Okta | `oauth.okta(address, app)` | yes | [2026-12-27](https://developer.okta.com/docs/api/openapi/okta-oauth/guides/overview) |  |
| Auth0 | `oauth.auth0(domain, app)` | yes | [2026-12-27](https://auth0.com/docs/get-started/applications/configure-applications-with-oidc-discovery) |  |
| Keycloak | `oauth.keycloak(realm_address, app)` | yes | [2026-12-27](https://www.keycloak.org/securing-apps/oidc-layers) |  |
| Amazon Cognito | `oauth.cognito(pool_id, app)` | yes | [2026-12-27](https://docs.aws.amazon.com/cognito/latest/developerguide/federation-endpoints.html) |  |
| any with OpenID Connect | `oauth.openid(address, app)` | if it says so | | |
| any with OAuth alone | `oauth.server(address, app)` | | | tokens only: it can't say who somebody is |

**What was tried.** The package signed in for real with Dex, and got tokens from a real Keycloak. **All the others were tested only against their documented answers and their public description pages**, because a real account is needed for more. The date says when that documentation was read: a provider can change afterwards. So try yours before you count on it, and open an issue when something differs.

**One company's Google accounts only:**

```binx
fn staff(google: oauth.Client) -> oauth.Client {
  google.company("shop.example")
}
```

Google's page shows only their accounts, and then the ID token is checked: a visitor can change what the page is asked, and not the token.

**Whose Microsoft accounts?** You always say it:

```binx
fn colleagues(app: oauth.App) -> oauth.Client {
  oauth.microsoft(oauth.Tenant("11111111-2222-3333-4444-555555555555"), app)
}
```

| | |
|---|---|
| `oauth.Tenant(id)` | your company's only, by its tenant's id |
| `oauth.AnyCompany` | any company's |
| `oauth.PersonalOnly` | personal ones, like Outlook's |
| `oauth.AnyAccount` | anybody with a Microsoft account gets in |

**Apple** has no secret to copy: the program signs one with the key file Apple gave you. So it has an App of its own, which `env.settings(oauth.AppleApp, "APPLE_")` reads too. And Apple answers with a form, so the second route is a `post`:

```binx
fn with_apple(pem: String, app_key: String, signed_in: fn(http.Request, oauth.User) -> http.Response!) -> http.Routes {
  let shop = oauth.AppleApp(
    id: "example.shop.web",
    team: "TEAM123456",
    key_id: "KEY1234567",
    pem: pem,
    back: "https://shop.example/auth/apple/callback"
  )
  let apple = oauth.apple(shop).key(app_key)
  http
    .routes()
    .get("/auth/apple", apple.redirect)
    .post("/auth/apple/callback", apple.callback(signed_in))
}
```

Apple says the person's name the first time only. Keep it then. The name comes through the browser, so the person can write what they want there.

**A provider of your own.** `profile` turns what it says into a `User`:

```binx
type Rider {
  number: String
  name: String
}

fn read_bixi(v: oauth.Visit) -> oauth.User! {
  let me = v.get("https://api.bixi.example/me")
  let rider: Rider = json.decode(me.encode())
  oauth.User(id: rider.number, name: rider.name, raw: me.encode())
}

fn bixi(app: oauth.App) -> oauth.Client {
  let provider = oauth.Provider(
    name: "bixi",
    endpoints: oauth.Endpoints(authorization: "https://bixi.example/sign-in", token: "https://bixi.example/token"),
    scopes: [oauth.OwnScope("trips")],
    profile: read_bixi
  )
  oauth.custom(provider, app)
}
```

The other fields of `Provider` are explained above each one in [oauth.bx](oauth.bx). For one that speaks OpenID Connect, `v.claims` has the checked claims, `v.userinfo()` asks for the rest, and `oauth.user_from(claims, more)` makes the user from both.

## Several providers

```binx
fn social(google: oauth.Client, github: oauth.Client, signed_in: fn(http.Request, oauth.User) -> http.Response!) -> http.Routes! {
  let all = oauth.any([google, github])
  http
    .routes()
    .get('/auth/{provider}', all.redirect)
    .get('/auth/{provider}/callback', all.callback(signed_in))
}
```

`any` refuses two clients with the same name or the same return address. `.named("staff")` gives a client another name, and `all.names()` gives them all, for your buttons.

## Between the two requests

The state, the nonce, the PKCE verifier, `next` and the note must wait until the visitor is back.

**In a cookie**, with `.key(...)`. It's encrypted (AES-256-GCM), so nobody can read or change it. It lives 10 minutes, scripts can't see it, and on `https` its name starts with `__Host-`, so that another site under your domain can't put its own in place. One sign-in per provider and browser waits at a time: with two tabs, the last one wins.

**In your own storage**, with `.keep_in(storage)`. The cookie then has only a random name, and an answer works **once**, whatever the browser does. `oauth.memory(10_000)` keeps them in the program: good for one server. For several, write the two functions:

```binx
type InDatabase implements oauth.Storage {
  db: sqlite.Conn

  fn put(self, id: String, data: String, seconds: Int) -> ! {
    let until = time.now().unix() + seconds
    self.db.exec("insert into sign_ins (id, data, until) values ({id}, {data}, {until})")
  }

  // In one step: two answers at the same moment must not both get it.
  fn take(self, id: String) -> String?! {
    let now = time.now().unix()
    let rows = self.db.query("delete from sign_ins where id = {id} returning data, until")
    if rows.len() == 0 or (rows[0].int("until") ?? 0) <= now {
      return none
    }
    rows[0].string("data")
  }
}
```

## When it goes wrong

The visitor gets a 401, "the sign-in didn't work: try again", or a 503 when the provider doesn't answer. They aren't told why. Your log is:

```binx
fn with_log(google: oauth.Client) -> oauth.Client {
  google.log(fn(e) { print("sign-in: {e.message}") }).on_failure(fn(_req, e) {
    // The person changed their mind: no need to alarm them.
    let why = oauth.reason(e) == oauth.Denied ? "cancelled" : "failed"
    http.redirect("/sign-in?why={why}")
  })
}
```

`oauth.reason(e)` says why, for programs. Your editor offers them all; these are their families:

| `oauth.` | |
|---|---|
| `Denied` | the person said no |
| `NoSignIn`, `WrongState`, `OtherProvider`, `TooLate`, `SentTwice`, `NoCode`, `TooLarge` | the answer isn't one this browser waits for: an old tab, cookies off, or somebody forged it |
| `WrongIssuer`, `WrongAudience`, `WrongNonce`, `WrongSignature`, `Expired` and the like | a token that isn't good |
| `TooOld`, `WrongClaim` | your own `max_age`, `company` and `require_claim` |
| `Refused` | the provider said no: `oauth.refusal(e)` has its word |
| `NoRefreshToken`, `NotSealed` | tokens that can't be renewed, or opened |
| `ProviderDown` | the provider doesn't answer, or answers nonsense |
| `WrongSetting` | a mistake in your program: the visitor gets a 500 |

`oauth.refusal(e)` is the provider's own word when it says no. The useful one is `InvalidGrant`: the refresh token isn't good any more, so the person must sign in again.

```binx
fn renewed(c: oauth.Client, old: oauth.Tokens) -> oauth.Tokens?! {
  c.refresh(old) catch e {
    if oauth.refusal(e) == oauth.InvalidGrant {
      return none    // send them to the sign-in page
    }
    return e
  }
}
```

No message has a secret, a code or a token in it, even when the provider repeats one in its answer.

## Asking for more

Each gives a new client, and changes nothing in the old one.

| | |
|---|---|
| `.scope(oauth.GoogleCalendarRead)` | one more thing to ask for |
| `.scopes([oauth.OpenId, oauth.Email])` | these, instead of the provider's usual |
| `.offline()` | a [refresh token](#tokens) too |
| `.prompt(oauth.ChooseAccount)` | let them choose another account. Also `SignInAgain`, `AskConsent` and `NoPage`. |
| `.hint("ana@example.com")` | the account to sign in with, when you know it |
| `.company("shop.example")` | Google: only the accounts of this company |
| `.with("allow_signup", "false")` | one more value for the page where people sign in, as its provider names it |
| `.max_age(300)` | the person must have typed their password in the last 5 minutes. `0`: now. For before something dangerous. |
| `.require_claim("team", "stock")` | a claim the ID token must have |
| `.check(rule)` | your own check of the ID token: `fn(jwt.Token) -> !` |
| `.trust_audience("our-phone-app")` | take tokens that are also for this other program of yours |
| `.resource("https://api.shop.example")` | the API the tokens are for |
| `.pushed()` | send the request to the provider first, and only its name through the browser |
| `.tokens_only()` | you want to call an API, and not to know who it is |
| `.named("staff")` | another name for the provider |

**Scopes** that people use most have a name that begins with their provider: `GoogleCalendarRead`, `GitHubRepositories`, `MicrosoftMailRead`, `DiscordServers`. Each text was read in the provider's documentation. The person's name and email address are always asked for. For all the others, write the provider's own text: `.scope(oauth.OwnScope("https://www.googleapis.com/auth/calendar.events"))`.

**A phone's app, or Google's button in a page**, gives you an ID token directly. `google.user_of(id_token, nonce)?` checks it and gives the user. Never take an **access** token for that: it doesn't say which program it was made for, so another program's would open accounts in yours.

## Tokens

`user.tokens` has `access_token`, `refresh_token`, `id_token`, `expires_at`, `scope`, and `expired()`, `scopes()`, `has_scope(oauth.GitHubRepositories)`. The person may allow less than you asked: look at `has_scope`.

They open somebody's account at the provider. `json.encode` and the logs leave them out. To keep them in a database, encrypt them:

```binx
fn keep(user: oauth.User, app_key: String) -> oauth.Tokens! {
  let text = user.tokens.sealed(app_key)     // for the database
  oauth.unsealed(text, app_key)
}
```

```binx
fn others(c: oauth.Client, old: oauth.Tokens) -> ! {
  let new = c.refresh(old)      // keep these: many providers take the old ones back
  let user = c.profile(new)     // who it is, again
  print(user.name)
  c.revoke(new)                 // gives them back
}
```

Many providers give a refresh token only when asked, and each wants to be asked in its own way. `.offline()` knows them all:

- **Google** gives one only when the person agrees, so not the second time they sign in. `.offline().prompt(oauth.AskConsent)` asks them again.
- **Slack** gives one when "token rotation" is on for your app, and **LinkedIn** only to the partners it chose.
- **Facebook** has none: `ready()` tells you.

## A token kept fresh

```binx
fn calendar(google: oauth.Client, tokens: oauth.Tokens, save: fn(oauth.Tokens) -> !) -> ! {
  let api = google.fresh(tokens, save)
  let page = api.http()?.get("https://www.googleapis.com/calendar/v3/users/me/calendarList")
  print(page.code)
}
```

Make one for each account, and share it between processes. The token is renewed a minute before it ends, once, and everybody who asked gets the new one.

- `save` is called with the new tokens **before** anybody gets them. Many providers take a refresh token only once, so losing the new one signs the person out. When `save` fails, the new tokens are kept and `save` is called again: the provider isn't asked twice.
- While a renewal fails and the old token still has some life, the old one is used.
- `api.token()?` gives the token, and `api.instead_of(token)?` another one after an API answered 401 to it.
- `c.own_fresh()` does the same for [the program's own token](#programs-devices-and-exchanges).
- **Several servers** with the same tokens would each renew them. Use `oauth.fresh_with(tokens, renew, save, settings)`: in `renew`, lock the row, read it again, and call `c.refresh` only when another server didn't already.

## Programs, devices and exchanges

```binx
fn more(c: oauth.Client, assertion: String, somebodys_token: String) -> ! {
  // The program itself, with nobody signed in (client credentials).
  let read = oauth.OwnScope("stock:read")
  let own = c.scopes([read]).own_tokens()
  print(own.token_type)

  // A television, or a command line: the person types a code elsewhere.
  let d = c.device()
  print("Go to {d.address} and type {d.code}")
  let hers = c.wait_for(d)         // c.poll(d) for a loop of your own
  print(hers.scope)

  // A signed text for tokens, as Google's service accounts do.
  let service = c.tokens_for(assertion)
  print(service.scope)

  // Somebody's token for another one: for another API, with fewer rights.
  let x = c.exchange(oauth.Exchange(token: somebodys_token, audience: "stock", scopes: [read]))
  print(x.scope)

  // For an API of yours: is this token good, and whose is it?
  let i = c.introspect(somebodys_token)
  print("{i.active} {i.subject} {i.has_scope(read)}")
}
```

An exchange can also take or ask for another kind of token: `kind: oauth.IdToken`, `wanted_kind: oauth.Jwt`.

**A program that registers itself**, with a provider that allows it:

```binx
fn join(address: String) -> oauth.Client! {
  let back = "https://shop.example/auth/sso/callback"
  let me = oauth.register(address, oauth.Registration(name: "Shop", backs: [back]), oauth.Settings())
  oauth.openid(address, me.app(back))    // keep the id and the secret for the next time
}
```

## How the program proves who it is

With its secret, in a header or in the form: the package does what the provider's page asks. `.auth(oauth.Basic)`, `.auth(oauth.Post)` or `.auth(oauth.SecretJwt)` decide it when the page is wrong. An empty secret is for a program that can't keep one, like an app on a phone: PKCE protects it.

Better, when the provider takes it: a private key. The provider knows only the public half, so there's no secret to steal from it, or on the way.

```binx
fn with_key(c: oauth.Client, pem: String) -> oauth.Client! {
  c.sign_with(jwt.es256(pem)?.named("shop-2026"))
}
```

## Signing out

End your own session first. Then, if the provider has a page for it:

```binx
fn sign_out(keycloak: oauth.Client, tokens: oauth.Tokens) -> http.Response! {
  keycloak.logout(tokens, "https://shop.example/")
}
```

**When somebody signs out elsewhere**, the provider can call a route of yours (back-channel logout). End the sessions of `o.user_id`, or only `o.session` when it isn't empty:

```binx
fn hear(keycloak: oauth.Client, end_sessions: fn(String, String) -> !) -> http.Routes {
  http.routes().post("/auth/keycloak/logout", keycloak.logged_out(fn(o) => end_sessions(o.user_id, o.session)))
}
```

`keycloak.read_logout(token)?` checks such a token for a route of your own.

## Testing your program

```binx
fn test_signing_in() -> ! {
  oauth.fake(oauth.Google, oauth.User(id: "1137", name: "Ana Tremblay", email: "ana@example.com"))
  let res = oauth.visit(routes(), "/auth/google?next=/orders")
  assert_eq(res.header_of("Location"), "/orders")

  oauth.fake_failure(oauth.Google, oauth.AccessDenied)
  assert_eq(oauth.visit(routes(), "/auth/google").code, 401)
}
```

There's no network. The cookie, the state and your own function are the real ones. `oauth.stop_faking(oauth.Google)` ends it, and `oauth.Named("staff")` is a provider that you gave a name. Like `http.fake`, it's for the process that calls it and the ones it starts afterwards.

## Settings

`client.with_settings(oauth.Settings(timeout_ms: 3000))`. The defaults:

| | | |
|---|---|---|
| `timeout_ms` | 10000 | a request to the provider ends in this time |
| `max_size` | 1 MiB | the largest answer of a provider |
| `max_depth` | 32 | how deep its JSON goes |
| `max_fields` | 100 | the most fields in an answer that is a form |
| `max_answer` | 64 KiB | the longest answer a visitor comes back with |
| `max_id_token` | 64 KiB | the longest ID token |
| `sign_in_seconds` | 600 | how long a person has to sign in |
| `leeway_seconds` | 60 | how far two computers' clocks may be apart |
| `logout_seconds` | 300 | the oldest logout token taken |
| `keep_seconds` | 86400 | how long the provider's addresses are kept |
| `provider_retry_ms` | 1000 | after a failure, how long before they're asked again |
| `max_waiting` | 10000 | requests that wait for them at once |
| `max_next` | 1000 | the longest page to go to |
| `cookie_name` | `""` | `__Host-oauth_` and the provider's name |
| `max_cookie` | 3900 | the longest cookie |
| `refresh_seconds` | 60 | a fresh token is renewed this long before its end |
| `retry_seconds` | 5 | after a renewal that failed, how long before the next |
| `assertion_audience` | `""` | who a signed proof is for, when the provider wants another name |
| `ca_file` | `""` | your company's own certificate authority |
| `allow_http` | `false` | take `http://` addresses. Only for a private network that nobody else is on. |
| `clock`, `device_wait_ms` | | for tests |

`http://` is always taken for this computer (`localhost`, `127.0.0.1`, `[::1]`), so that you can try things out.

## What can go wrong, attack by attack

[RFC 9700](https://www.rfc-editor.org/rfc/rfc9700.html) lists the attacks on OAuth that were seen for real. This is each of them, in its order. "Test" is the name in [tests/attacks_test.bx](tests/attacks_test.bx).

| | What the attacker does | What stops it here |
|---|---|---|
| 4.1 | Changes the return address, so that the code goes to them. | The address is a setting of yours, never the visitor's. It's sent again with the code, so the provider compares the two. Register it letter for letter at the provider, without `*`. Test `4_1`. |
| 4.2, 4.3 | Reads the code in the address: in the history, or in what the browser tells the next site. | A code works once and only with this browser's cookie. The answers say `no-referrer` and `no-store`. Tokens never go in an address. Tests `4_2`, `4_3`. |
| 4.4 | Runs a dishonest provider, and uses it to get codes made for an honest one (a mix-up). | Each sign-in belongs to one provider, and each provider has its own return address. The `iss` in the answer is compared when it's there, and required when the provider says it always sends it (RFC 9207). Tests `4_4`. |
| 4.5 | Puts somebody's stolen code in their own browser. | PKCE, always, and the nonce in the ID token. Tests `4_5`. |
| 4.6 | Puts somebody else's access token in place of the real one. | Tokens come only from the provider, directly. `at_hash` ties the access token to the ID token, and the profile must be about the same person. Test `4_6`. |
| 4.7 | Makes your browser finish *their* sign-in. You then type your card number in their account. | The `state`, tied to this browser by the cookie. Tests `4_7`. |
| 4.8 | Takes PKCE out of the request. | It's always there, always `S256`, and `.with(...)` refuses to touch it. Test `4_8`. |
| 4.9 | Gets the token from a dishonest API. | The package sends it only to the provider, and follows no redirect. With `fresh.http()`, the address is yours to choose: use a token only for its own API, and `.resource(...)` to say which. Test `4_9`. |
| 4.10 | Uses a stolen access token. | Not stopped: tokens tied to a key (DPoP, mutual TLS) aren't here yet. Ask for few scopes, and keep tokens `sealed`. |
| 4.11 | Sends a link to your sign-in page that ends on their site. | `next` takes only a page of your site. Test `4_11`. |
| 4.12 | Makes a redirect carry the secret along. | A redirect from the provider is a failure, and visitors are sent on with a 303, which drops forms. Test `4_12`. |
| 4.13 | Goes around a proxy that ends HTTPS. | For your server: let nobody reach it except through the proxy. |
| 4.14 | Uses a stolen refresh token. | The new one replaces the old, and is saved before it's used. Test `4_14`. |
| 4.15 | Names their program like somebody's id. | For providers. |
| 4.16 | Puts the sign-in page in an invisible frame. | For providers. |
| 4.17 | Listens to messages between windows. | Not used here: answers come in an address or a form. |

And what the other standards add:

| | |
|---|---|
| A token made for another program | refused: its audience isn't you ([id_token_test.bx](tests/id_token_test.bx)) |
| `alg: none`, or the public key used as a shared secret | refused: the algorithm comes from the provider's keys |
| An expired token, one from the future, one without an end | refused, with a minute of tolerance |
| An ID token sent as a logout notice, or the other way round | refused |
| An unverified email address used to join accounts | `user.email` is empty |
| A provider that answers with gigabytes, or a byte a second | stopped at `max_size` and `timeout_ms` |
| A provider's page that names another provider, or an address on your own computer | refused |

**Yours to do**: serve your site on `https`, make a **new** session after signing in (an old one could be known to somebody), keep the client secret and the key out of your code, and never show `claimed_email` as a checked address.

## Compared with Socialite, Go and Rust

| | this package | Socialite | Go: `x/oauth2` + `go-oidc` | Rust: `openidconnect` |
|---|---|---|---|---|
| The two routes, ready | yes | yes | you write them | you write them |
| state, nonce and PKCE made, kept and checked | always | state always, PKCE if asked | you keep and compare them | you keep them |
| Providers by name | 15 | 8, and many from others | addresses only (`goth` has more than 60) | none |
| The email is given only when verified | yes | no | up to you | up to you |
| `iss` in the answer (RFC 9207) | yes | no | up to you | up to you |
| A token kept fresh | yes, and saved | no | yes; saving is up to you | no |
| Client credentials, refresh, device code | yes | refresh | yes | yes |
| Token exchange, revocation, introspection | yes | no | exchange through extra values | revocation, introspection |
| Pushed requests (RFC 9126) | yes | no | no | no |
| `private_key_jwt`, `client_secret_jwt` | yes | no | no | no |
| Sending the visitor to sign out there | yes | no | you write the address | yes |
| Back-channel logout | yes | no | yes | no |
| Password and implicit grants | no, on purpose | no | password | both |
| DPoP | no | no | no | no |
| Claims kept at another address (distributed claims) | no | no | yes | no |
| Encrypted ID tokens, HS256 ID tokens | no | no | no | HS256 |

From Socialite: `Socialite::driver('google')->redirect()` is `google.redirect`, `->user()` is `google.user(req)`, `->stateless()` doesn't exist, `->scopes([...])` is `.scope(...)`, `->setScopes([...])` is `.scopes([...])`, `->with([...])` is `.prompt(...)`, `.hint(...)`, `.offline()`, `.company(...)` or `.with(name, value)`, `getId()` is `user.id`, `getEmail()` is `user.email` or `user.claimed_email`, `Socialite::fake(...)` is `oauth.fake(...)`.

## Speed

A sign-in waits for the provider's network, a tenth of a second or more. These are what the program itself adds. [bench/run.sh](bench/run.sh) runs the three programs in turns, three times, and keeps the best. On an Apple M1 that other programs were using too, on 2026-12-27:

| One takes | BinX | BinX, `--unchecked` | Go | Rust |
|---|---|---|---|---|
| check of an ID token, RS256 | 91 us | 91 us | 44 us | 156 us |
| check of an ID token, ES256 | 73 us | 73 us | 73 us | 225 us |
| a sign-in begun | 5.8 us | 5.9 us | 4.2 us | 8.2 us |
| a fresh token, 1 reader | 0.58 us | 0.59 us | 0.05 us | - |
| a fresh token, 100 readers | 0.62 us | 0.65 us | 0.16 us | - |

- **An RS256 token takes twice Go's time.** 73 of the 91 microseconds are the signature itself. BinX's `crypto` needs 73 for it, Go 32 and Rust's `ring` 37. ES256 is the same in BinX and Go.
- **A sign-in** is the address with its state, nonce and PKCE, and the encrypted cookie.
- **The fresh token** is kept by a process, and asking it is a message there and back. Go reads a variable behind a lock, which is about ten times faster. Half a microsecond is nothing beside the request it's for.
- The Rust crate has nothing that keeps a token fresh.

## Limits

- Not there: tokens tied to a key (DPoP, mutual TLS), a client certificate as proof, encrypted ID tokens, claims kept at another address, ID tokens signed with the shared secret (HS256), signed request objects, front-channel logout, session management frames, more than one answer per state.
- Left out on purpose: the password grant and the implicit flow. OAuth 2.1 removed both.
- With the cookie, one sign-in per provider and browser waits at a time.
- The client side only. This package isn't a provider: it doesn't give tokens to others.
- Facebook, GitHub, Discord, Bitbucket and X speak OAuth and not OpenID Connect, so who it is comes from their API and not from a signed token.

## Testing

```sh
./test.sh            # 123 tests, on this computer only; every line of the package must run
interop/run.sh       # the same package with a real Dex and a real Keycloak, in Docker
```

- A strict provider made for the tests ([tests/sso.bx](tests/sso.bx)), which can be told to lie in every way.
- One test for each attack above that a client can stop.
- The examples of RFC 7636, 7662, 8628, 8693, 9126 and 9207, and the key and tokens of OpenID Connect Core.
- A thousand random ID tokens judged by Go's `go-oidc` ([tools/golden-go](tools/golden-go)): this package never takes one that Go refuses. It's stricter about `azp`, extra audiences, tokens without `sub` or `iat`, tokens from the future, the last second of a token, and a signature written in an odd way.
- The fresh token in 20 other orders of its processes (`--seeds`).
- Thousands of answers, cookies, tokens and pages made of junk: never a crash, never a sign-in.
- `interop/run.sh` signs in through Dex with PKCE, renews, introspects and signs a device in. With Keycloak it proves itself in four ways, pushes a request, exchanges a token and takes one back.

## License

[Apache-2.0](LICENSE). The examples of the standards in the tests are quoted: see [NOTICE](NOTICE).
