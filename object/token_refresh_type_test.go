// Copyright 2026 IntegrAllTech Ltda.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package object

import (
	"encoding/json"
	"testing"
	"time"
)

// A refresh token must never satisfy a relying party that requires tokenType=access-token
// (archbase-security-oidc: required-claims.tokenType). In JWT-Custom the refresh token
// carried "TokenType" (capital T) next to the inherited tokenType="access-token".
func TestRefreshTokenIsNeverAnAccessToken(t *testing.T) {
	expire := time.Now().Add(24 * time.Hour)
	for _, format := range []string{"JWT", "JWT-Empty", "JWT-Custom", "JWT-Standard"} {
		app := &Application{TokenFormat: format, TokenFields: []string{"Email"}}
		access, refresh, err := buildTokenClaims(app, claimsFor(userWithSecrets()), expire)
		if err != nil {
			t.Fatalf("%s: %v", format, err)
		}
		a, r := asMap(t, access), asMap(t, refresh)
		if a["tokenType"] != "access-token" {
			t.Errorf("%s: access tokenType = %v, want access-token", format, a["tokenType"])
		}
		if r["tokenType"] != "refresh-token" {
			t.Errorf("%s: refresh tokenType = %v, want refresh-token", format, r["tokenType"])
		}
		if _, ok := r["TokenType"]; ok {
			t.Errorf("%s: refresh carries a second type key \"TokenType\"", format)
		}
		if r["exp"] == a["exp"] {
			t.Errorf("%s: refresh exp equals access exp (%v)", format, r["exp"])
		}
	}
}

func TestBuildTokenClaimsRejectsUnknownFormat(t *testing.T) {
	if _, _, err := buildTokenClaims(&Application{TokenFormat: "JWT-X"}, claimsFor(userWithSecrets()), time.Now()); err == nil {
		t.Fatal("unknown TokenFormat accepted")
	}
}

func asMap(t *testing.T, v interface{}) map[string]interface{} {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	m := map[string]interface{}{}
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m
}
