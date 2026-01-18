package main

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	r.GET("/message", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "hello from auth service"})
	})

	r.GET("/health", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	cert, err := tls.LoadX509KeyPair("/certs/auth.crt", "/certs/auth.key")
	if err != nil {
		panic(err)
	}
	caCert, err := os.ReadFile("/certs/ca.crt")
	if err != nil {
		panic(err)
	}
	caCertPool := x509.NewCertPool()
	caCertPool.AppendCertsFromPEM(caCert)

	server := &http.Server{
		Addr:    ":8080",
		Handler: r,
		TLSConfig: &tls.Config{
			Certificates: []tls.Certificate{cert},
			ClientAuth:   tls.RequireAndVerifyClientCert,
			ClientCAs:    caCertPool,
		},
	}
	fmt.Println("Auth service listening on https://0.0.0.0:8080")
	server.ListenAndServeTLS("", "")
}
