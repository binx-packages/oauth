// Makes ID tokens of every kind, good and bad, and writes what go-oidc says
// of each. tests/golden_test.bx reads them: this package must never take one
// that Go refuses, and must give a reason for each it refuses alone.
//
//	go run . 1000 7 > ../../tests/data/id_tokens.txt
package main

import (
	"bufio"
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	crand "crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	jose "github.com/go-jose/go-jose/v4"
)

const (
	issuer = "https://sso.shop.example"
	client = "shop"
	nonce  = "the-nonce-of-this-sign-in"
	access = "access-for-tests"
	now    = 1767225600 // 2026-01-01
)

func pick(r *rand.Rand, usual any, others ...any) any {
	if r.Intn(8) > 0 {
		return usual
	}
	return others[r.Intn(len(others))]
}

func atHash(alg string) string {
	var sum []byte
	switch {
	case strings.HasSuffix(alg, "256"):
		s := sha256.Sum256([]byte(access))
		sum = s[:]
	case strings.HasSuffix(alg, "384"):
		s := sha512.Sum384([]byte(access))
		sum = s[:]
	default:
		s := sha512.Sum512([]byte(access))
		sum = s[:]
	}
	return base64.RawURLEncoding.EncodeToString(sum[:len(sum)/2])
}

type missing struct{}

func claims(r *rand.Rand, alg string) map[string]any {
	all := map[string]any{
		"iss":     pick(r, issuer, issuer+"/", "https://evil.example", missing{}, 7, "", strings.ToUpper(issuer)),
		"sub":     pick(r, "ana-1", missing{}, "", 12),
		"aud":     pick(r, client, []any{client}, []any{client, "another"}, "another", []any{}, missing{}, 3, []any{"another", client}, "Shop"),
		"exp":     pick(r, now+300, now-1, now, now+1, missing{}, float64(now)+0.5, "soon", -5, now-86400),
		"iat":     pick(r, now-10, now+86400, missing{}, "x", 0),
		"nbf":     pick(r, missing{}, now-10, now+86400, "x"),
		"nonce":   pick(r, nonce, "another-one", missing{}, "", 4),
		"azp":     pick(r, missing{}, client, "another", 5),
		"at_hash": pick(r, atHash(alg), missing{}, "AAAA", atHash(alg)+"x"),
		"email":   "ana@example.com",
	}
	for k, v := range all {
		if v == (missing{}) {
			delete(all, k)
		}
	}
	return all
}

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

func main() {
	n, seed := 1000, int64(7)
	if len(os.Args) > 2 {
		n, _ = strconv.Atoi(os.Args[1])
		seed, _ = strconv.ParseInt(os.Args[2], 10, 64)
	}
	r := rand.New(rand.NewSource(seed))

	// Keys of one run: their private halves are never written.
	rsaKey, _ := rsa.GenerateKey(crand.Reader, 2048)
	ecKey, _ := ecdsa.GenerateKey(elliptic.P256(), crand.Reader)
	ec384, _ := ecdsa.GenerateKey(elliptic.P384(), crand.Reader)
	_, edKey, _ := ed25519.GenerateKey(crand.Reader)
	stranger, _ := ecdsa.GenerateKey(elliptic.P256(), crand.Reader)
	type key struct {
		alg     string
		private any
		public  crypto.PublicKey
	}
	keys := []key{
		{"RS256", rsaKey, rsaKey.Public()},
		{"PS256", rsaKey, rsaKey.Public()},
		{"ES256", ecKey, ecKey.Public()},
		{"ES384", ec384, ec384.Public()},
		{"EdDSA", edKey, edKey.Public()},
	}
	set := jose.JSONWebKeySet{}
	static := &oidc.StaticKeySet{}
	var algs []string
	for _, k := range keys {
		set.Keys = append(set.Keys, jose.JSONWebKey{Key: k.public, KeyID: k.alg, Algorithm: k.alg, Use: "sig"})
		static.PublicKeys = append(static.PublicKeys, k.public)
		algs = append(algs, k.alg)
	}
	verifier := oidc.NewVerifier(issuer, static, &oidc.Config{
		ClientID:             client,
		SupportedSigningAlgs: algs,
		Now:                  func() time.Time { return time.Unix(now, 0) },
	})

	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	jwks, _ := json.Marshal(set)
	fmt.Fprintln(out, string(jwks))

	for i := 0; i < n; i++ {
		k := keys[r.Intn(len(keys))]
		payload, _ := json.Marshal(claims(r, k.alg))
		private := k.private
		kid := k.alg
		attack := r.Intn(40)
		if attack == 0 && k.alg == "ES256" {
			private = stranger
		}
		signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.SignatureAlgorithm(k.alg), Key: private},
			(&jose.SignerOptions{}).WithType("JWT").WithHeader("kid", kid))
		if err != nil {
			panic(err)
		}
		signed, err := signer.Sign(payload)
		if err != nil {
			panic(err)
		}
		token, _ := signed.CompactSerialize()
		parts := strings.Split(token, ".")
		switch attack {
		case 1: // one byte changed somewhere
			b := []byte(token)
			at := r.Intn(len(b))
			b[at] = "ABCDEFGHabcdefgh0123456789-_."[r.Intn(29)]
			token = string(b)
		case 2: // no signature, and the header says so
			token = b64([]byte(`{"alg":"none","typ":"JWT"}`)) + "." + parts[1] + "."
		case 3: // the header names another algorithm
			token = b64([]byte(`{"alg":"HS256","typ":"JWT","kid":"RS256"}`)) + "." + parts[1] + "." + parts[2]
		case 4: // another body under the same signature
			token = parts[0] + "." + b64([]byte(`{"iss":"`+issuer+`","sub":"boss","aud":"shop","exp":9999999999}`)) + "." + parts[2]
		case 5:
			token = token[:r.Intn(len(token))]
		}

		verdict := "ok"
		id, err := verifier.Verify(context.Background(), token)
		if err != nil {
			verdict = "refused"
		} else if id.Nonce != nonce {
			// go-oidc leaves the nonce to the program.
			verdict = "nonce"
		} else if id.AccessTokenHash != "" && id.VerifyAccessToken(access) != nil {
			verdict = "at_hash"
		}
		fmt.Fprintln(out, verdict, token)
	}
}
