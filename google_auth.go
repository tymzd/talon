package main

import (
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

func newGoogleOAuthConf(clientID, clientSecret, redirectURL string) *oauth2.Config {
	return &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		Endpoint:     google.Endpoint,
		RedirectURL:  redirectURL,
		Scopes:       []string{"https://www.googleapis.com/auth/googlehealth.sleep.readonly"},
	}
}
