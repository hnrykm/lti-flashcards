// Package lti handles the LTI 1.3 launch: the login step, checking the signed
// id_token from the LMS, and the claim checks the spec requires.
package lti

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"
)

// Claims is the part of the id_token payload the app uses.
type Claims struct {
	Issuer          string   `json:"iss"`
	Subject         string   `json:"sub"`
	Audience        Audience `json:"aud"`
	AuthorizedParty string   `json:"azp"`
	ExpiresAt       int64    `json:"exp"`
	IssuedAt        int64    `json:"iat"`
	Nonce           string   `json:"nonce"`
	Name            string   `json:"name"`

	DeploymentID string   `json:"https://purl.imsglobal.org/spec/lti/claim/deployment_id"`
	MessageType  string   `json:"https://purl.imsglobal.org/spec/lti/claim/message_type"`
	Version      string   `json:"https://purl.imsglobal.org/spec/lti/claim/version"`
	Roles        []string `json:"https://purl.imsglobal.org/spec/lti/claim/roles"`
	Context      struct {
		ID string `json:"id"`
	} `json:"https://purl.imsglobal.org/spec/lti/claim/context"`
}

// Audience is the aud claim. A JWT may send one string or an array.
type Audience []string

func (a *Audience) UnmarshalJSON(b []byte) error {
	var one string
	if json.Unmarshal(b, &one) == nil {
		*a = Audience{one}
		return nil
	}
	return json.Unmarshal(b, (*[]string)(a))
}

// Validate checks every claim the LTI 1.3 security framework requires. The
// signature must already be verified.
func (c Claims) Validate(p platform, nonce string, nonceUsed bool) error {
	now := time.Now().Unix()
	const skew = 60 // seconds of clock difference allowed between the LMS and us

	switch {
	case c.Issuer != p.Issuer:
		return errors.New("iss is not the registered platform")
	case !slices.Contains(c.Audience, p.ClientID):
		return errors.New("aud does not include our client_id")
	case len(c.Audience) > 1 && c.AuthorizedParty != p.ClientID:
		return errors.New("azp must be our client_id when aud has several values")
	case c.ExpiresAt == 0 || now > c.ExpiresAt+skew:
		return errors.New("token expired")
	case c.IssuedAt == 0 || c.IssuedAt > now+skew:
		return errors.New("iat is missing or in the future")
	case c.Nonce == "" || c.Nonce != nonce:
		return errors.New("nonce does not match the login request")
	case nonceUsed:
		return errors.New("nonce was already used")
	case c.DeploymentID != p.DeploymentID:
		return errors.New("deployment_id is not registered")
	case c.MessageType != "LtiResourceLinkRequest":
		return errors.New("message_type is not supported")
	case c.Version != "1.3.0":
		return errors.New("LTI version is not supported")
	case c.Subject == "":
		return errors.New("sub is required")
	case c.Context.ID == "":
		return errors.New("context claim is required: launch from inside a course")
	}
	return nil
}

// instructorRoles are the roles allowed to edit decks.
var instructorRoles = []string{
	"http://purl.imsglobal.org/vocab/lis/v2/membership#Instructor",
	"http://purl.imsglobal.org/vocab/lis/v2/membership#ContentDeveloper",
	"http://purl.imsglobal.org/vocab/lis/v2/membership#Administrator",
	"http://purl.imsglobal.org/vocab/lis/v2/institution/person#Administrator",
	"http://purl.imsglobal.org/vocab/lis/v2/system/person#Administrator",
}

// IsInstructor reports whether the user may edit. Teaching assistants
// (membership/Instructor#TeachingAssistant) count as instructors.
func (c Claims) IsInstructor() bool {
	for _, r := range c.Roles {
		if slices.Contains(instructorRoles, r) ||
			strings.HasPrefix(r, "http://purl.imsglobal.org/vocab/lis/v2/membership/Instructor#") {
			return true
		}
	}
	return false
}
