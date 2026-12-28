// The Rust side of the speed table, with openidconnect.
use aes_gcm::aead::{Aead, AeadCore, KeyInit, OsRng};
use aes_gcm::Aes256Gcm;
use base64::{engine::general_purpose::URL_SAFE_NO_PAD, Engine};
use openidconnect::core::*;
use openidconnect::*;
use std::str::FromStr;
use std::time::Instant;

fn told(name: &str, start: Instant, n: u128, answer: usize) {
    println!("{name} {} {answer}", start.elapsed().as_nanos() / n);
}

fn main() {
    let text = std::fs::read_to_string("data/tokens.txt").unwrap();
    let lines: Vec<&str> = text.lines().collect();
    let keys: CoreJsonWebKeySet = serde_json::from_str(lines[0]).unwrap();
    let issuer = IssuerUrl::new("https://sso.shop.example".into()).unwrap();
    let nonce = Nonce::new("the-nonce-of-this-sign-in".into());

    for (i, alg) in [CoreJwsSigningAlgorithm::RsaSsaPkcs1V15Sha256, CoreJwsSigningAlgorithm::EcdsaP256Sha256].iter().enumerate() {
        let verifier = CoreIdTokenVerifier::new_public_client(ClientId::new("shop".into()), issuer.clone(), keys.clone())
            .set_allowed_algs([alg.clone()]);
        let start = Instant::now();
        let mut good = 0;
        for _ in 0..5000 {
            let token = CoreIdToken::from_str(lines[i + 1]).unwrap();
            if let Ok(claims) = token.claims(&verifier, &nonce) {
                good += (claims.email().is_some() && claims.email_verified() == Some(true)) as usize;
            }
        }
        told(["id_token_RS256", "id_token_ES256"][i], start, 5000, good);
    }

    let client = CoreClient::new(ClientId::new("shop".into()), issuer, keys)
        .set_auth_uri(AuthUrl::new("https://sso.shop.example/authorize".into()).unwrap())
        .set_redirect_uri(RedirectUrl::new("https://shop.example/back".into()).unwrap());
    let seal = Aes256Gcm::new(&Aes256Gcm::generate_key(OsRng));
    let start = Instant::now();
    let mut good = 0;
    for _ in 0..20_000 {
        let (challenge, verifier) = PkceCodeChallenge::new_random_sha256();
        let (address, state, nonce) = client
            .authorize_url(CoreAuthenticationFlow::AuthorizationCode, || CsrfToken::new_random_len(32), || Nonce::new_random_len(32))
            .add_scope(Scope::new("email".into()))
            .set_pkce_challenge(challenge)
            .url();
        let now = std::time::SystemTime::now().duration_since(std::time::UNIX_EPOCH).unwrap().as_secs();
        let kept = serde_json::json!({"client": "https://sso.shop.example", "made_at": now, "next": "/orders", "note": "",
            "state": state.secret(), "nonce": nonce.secret(), "verifier": verifier.secret()});
        let n = Aes256Gcm::generate_nonce(&mut OsRng);
        let mut saved = n.to_vec();
        saved.extend(seal.encrypt(&n, kept.to_string().as_bytes()).unwrap());
        let saved = URL_SAFE_NO_PAD.encode(saved);
        good += (address.as_str().contains("code_challenge_method=S256") && saved.len() > 300) as usize;
    }
    told("begin", start, 20_000, good);
}
