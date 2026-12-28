// The Go side of the speed table, with golang.org/x/oauth2 and go-oidc.
// `bench-go make` writes ../data/tokens.txt first.
package main

import (
	"bufio"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	jose "github.com/go-jose/go-jose/v4"
	"golang.org/x/oauth2"
)

const (
	issuer = "https://sso.shop.example"
	nonce  = "the-nonce-of-this-sign-in"
)

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

// Keys and tokens for one run: nothing signed with them is worth anything.
func make_() {
	rsaKey := must(rsa.GenerateKey(rand.Reader, 2048))
	ecKey := must(ecdsa.GenerateKey(elliptic.P256(), rand.Reader))
	set := jose.JSONWebKeySet{Keys: []jose.JSONWebKey{
		{Key: rsaKey.Public(), KeyID: "RS256", Algorithm: "RS256", Use: "sig"},
		{Key: ecKey.Public(), KeyID: "ES256", Algorithm: "ES256", Use: "sig"},
	}}
	claims := must(json.Marshal(map[string]any{
		"iss": issuer, "aud": "shop", "sub": "ana-1", "nonce": nonce,
		"iat": time.Now().Unix(), "exp": time.Now().Unix() + 86400,
		"email": "ana@example.com", "email_verified": true, "name": "Ana Tremblay",
	}))
	lines := []string{string(must(json.Marshal(set)))}
	for alg, key := range map[string]any{"RS256": rsaKey, "ES256": ecKey} {
		s := must(jose.NewSigner(jose.SigningKey{Algorithm: jose.SignatureAlgorithm(alg), Key: key},
			(&jose.SignerOptions{}).WithType("JWT").WithHeader("kid", alg)))
		token := must(must(s.Sign(claims)).CompactSerialize())
		if alg == "RS256" && len(lines) == 2 {
			lines = []string{lines[0], token, lines[1]}
		} else {
			lines = append(lines, token)
		}
	}
	if err := os.WriteFile("../data/tokens.txt", []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		panic(err)
	}
}

func told(name string, start time.Time, n int, answer int64) {
	fmt.Println(name, time.Since(start).Nanoseconds()/int64(n), answer)
}

func random() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func main() {
	if len(os.Args) > 1 {
		make_()
		return
	}
	file := must(os.Open("../data/tokens.txt"))
	in := bufio.NewScanner(file)
	in.Buffer(nil, 1<<20)
	var lines []string
	for in.Scan() {
		lines = append(lines, in.Text())
	}
	var set jose.JSONWebKeySet
	if err := json.Unmarshal([]byte(lines[0]), &set); err != nil {
		panic(err)
	}
	static := &oidc.StaticKeySet{}
	for _, k := range set.Keys {
		static.PublicKeys = append(static.PublicKeys, k.Key)
	}

	ctx := context.Background()
	for i, alg := range []string{"RS256", "ES256"} {
		// One key each, so that Go doesn't try the other one first.
		one := &oidc.StaticKeySet{PublicKeys: static.PublicKeys[i : i+1]}
		v := oidc.NewVerifier(issuer, one, &oidc.Config{ClientID: "shop", SupportedSigningAlgs: []string{alg}})
		start := time.Now()
		good := int64(0)
		for range 5000 {
			id, err := v.Verify(ctx, lines[i+1])
			if err == nil && id.Nonce == nonce {
				var who struct {
					Name     string `json:"name"`
					Email    string `json:"email"`
					Verified bool   `json:"email_verified"`
				}
				if id.Claims(&who) == nil {
					good++
				}
			}
		}
		told("id_token_"+alg, start, 5000, good)
	}

	// A sign-in: the address, and what to remember, encrypted.
	conf := &oauth2.Config{ClientID: "shop", RedirectURL: "https://shop.example/back", Scopes: []string{"openid", "email"},
		Endpoint: oauth2.Endpoint{AuthURL: issuer + "/authorize", TokenURL: issuer + "/token"}}
	key := make([]byte, 32)
	rand.Read(key)
	seal := must(cipher.NewGCM(must(aes.NewCipher(key))))
	start := time.Now()
	good := int64(0)
	for range 20_000 {
		state, non, verifier := random(), random(), oauth2.GenerateVerifier()
		address := conf.AuthCodeURL(state, oidc.Nonce(non), oauth2.S256ChallengeOption(verifier))
		text := must(json.Marshal(map[string]any{"client": issuer, "made_at": time.Now().Unix(), "next": "/orders",
			"note": "", "state": state, "nonce": non, "verifier": verifier}))
		n := make([]byte, 12)
		rand.Read(n)
		saved := base64.RawURLEncoding.EncodeToString(seal.Seal(n, n, text, nil))
		if strings.Contains(address, "&code_challenge_method=S256") && len(saved) > 300 {
			good++
		}
	}
	told("begin", start, 20_000, good)

	source := oauth2.ReuseTokenSource(&oauth2.Token{AccessToken: "access-for-tests", Expiry: time.Now().Add(time.Hour)}, nil)
	for _, readers := range []int{1, 100} {
		start := time.Now()
		var good atomic.Int64
		var all sync.WaitGroup
		for range readers {
			all.Add(1)
			go func() {
				defer all.Done()
				mine := int64(0)
				for range 400_000 / readers {
					t, err := source.Token()
					if err == nil && t.AccessToken == "access-for-tests" {
						mine++
					}
				}
				good.Add(mine)
			}()
		}
		all.Wait()
		name := "fresh_1_reader"
		if readers > 1 {
			name = "fresh_100_readers"
		}
		told(name, start, 400_000, good.Load())
	}
}
