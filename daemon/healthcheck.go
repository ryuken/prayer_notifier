package main

import (
	"log"
	"net/http"
	"time"
)

const healthcheckURL = "https://hc-ping.com/de4f273c-05c3-44e2-b613-badc9dc1abfe"

var healthcheckClient = &http.Client{Timeout: 10 * time.Second}

// pingHealthcheck reports to healthchecks.io that the daemon is alive.
func pingHealthcheck() {
	resp, err := healthcheckClient.Get(healthcheckURL)
	if err != nil {
		log.Println("Healthcheck ping failed:", err)
		return
	}
	resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Println("Healthcheck ping returned status", resp.Status)
	}
}
