package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// plexLogin gets a Plex token the way Plex's own "Sign in" does: it asks plex.tv for a PIN, you
// approve it in your browser, and the token is printed. Nothing is saved.
func plexLogin() int {
	idb := make([]byte, 8)
	rand.Read(idb)
	clientID := "quartermarr-" + hex.EncodeToString(idb)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	hdr := func(r *http.Request) {
		r.Header.Set("Accept", "application/json")
		r.Header.Set("X-Plex-Product", "Quartermarr")
		r.Header.Set("X-Plex-Client-Identifier", clientID)
	}
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, "https://plex.tv/api/v2/pins?strong=true", nil)
	hdr(req)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Println("Could not reach plex.tv:", err)
		return 1
	}
	var pin struct {
		ID   int    `json:"id"`
		Code string `json:"code"`
	}
	err = json.NewDecoder(resp.Body).Decode(&pin)
	resp.Body.Close()
	if err != nil || resp.StatusCode > 299 || pin.Code == "" {
		fmt.Println("plex.tv did not give a sign-in code (HTTP", resp.StatusCode, ")")
		return 1
	}
	link := "https://app.plex.tv/auth#?" + strings.ReplaceAll(url.Values{
		"clientID":                 {clientID},
		"code":                     {pin.Code},
		"context[device][product]": {"Quartermarr"},
	}.Encode(), "+", "%20")
	fmt.Println("Open this link in your browser and approve the sign-in:")
	fmt.Println()
	fmt.Println("  " + link)
	fmt.Println()
	fmt.Println("Waiting for you to approve (up to 5 minutes)...")

	tick := time.NewTicker(2 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			fmt.Println("Timed out. Run the command again.")
			return 1
		case <-tick.C:
		}
		u := fmt.Sprintf("https://plex.tv/api/v2/pins/%d?code=%s", pin.ID, url.QueryEscape(pin.Code))
		r, _ := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		hdr(r)
		resp, err := http.DefaultClient.Do(r)
		if err != nil {
			continue
		}
		var st struct {
			AuthToken *string `json:"authToken"`
		}
		json.NewDecoder(resp.Body).Decode(&st)
		resp.Body.Close()
		if st.AuthToken != nil && *st.AuthToken != "" {
			fmt.Println()
			fmt.Println("Your Plex token (keep it secret):")
			fmt.Println()
			fmt.Println("  " + *st.AuthToken)
			return 0
		}
	}
}
