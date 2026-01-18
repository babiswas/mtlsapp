package main

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	authBaseURL := "https://auth:8080"

	// Load client cert
	clientCert, err := tls.LoadX509KeyPair("/certs/api.crt", "/certs/api.key")
	if err != nil {
		panic(err)
	}

	// Load CA to verify server cert
	caCert, err := os.ReadFile("/certs/ca.crt")
	if err != nil {
		panic(err)
	}
	caCertPool := x509.NewCertPool()
	caCertPool.AppendCertsFromPEM(caCert)

	// Setup HTTPS client with mTLS
	tlsConfig := &tls.Config{
		Certificates:       []tls.Certificate{clientCert},
		RootCAs:            caCertPool,
		InsecureSkipVerify: false,
	}

	client := &http.Client{
		Timeout:   5 * time.Second,
		Transport: &http.Transport{TLSClientConfig: tlsConfig},
	}

	r := gin.Default()
	r.GET("/message", func(c *gin.Context) {
		resp, err := client.Get(authBaseURL + "/message")
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}
		defer resp.Body.Close()

		var authResp map[string]string
		if err := json.NewDecoder(resp.Body).Decode(&authResp); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "invalid auth response"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": authResp["message"] + " + hello from api service",
		})
	})

	srv := &http.Server{
		Addr:    ":8080",
		Handler: r,
		TLSConfig: &tls.Config{
			Certificates: []tls.Certificate{clientCert},
		},
	}

	log.Fatal(srv.ListenAndServeTLS("", ""))
}
