package main

import (
	"log"
	"net"
	"os"

	"github.com/joho/godotenv"
	"google.golang.org/grpc"
)

func main() {
	_ = godotenv.Load()

	rekorURL := os.Getenv("REKOR_URL")
	privateKey := os.Getenv("PRIVATE_KEY")
	port := os.Getenv("PORT")
	if rekorURL == "" || privateKey == "" || port == "" {
		log.Fatal("REKOR_URL, PRIVATE_KEY and PORT must be set in .env")
	}

	lis, err := net.Listen("tcp", "127.0.0.1:"+port)
	if err != nil {
		log.Fatal(err)
	}

	g := grpc.NewServer()
	log.Printf("gRPC service running on 127.0.0.1:%s (rekor: %s, key: %s)", port, rekorURL, privateKey)
	log.Fatal(g.Serve(lis))
}