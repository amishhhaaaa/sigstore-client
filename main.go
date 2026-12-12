package main

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"google.golang.org/grpc"

	pb "github.com/amishhhaaaa/sigstore-client/gen/sigstorepb"
)

type server struct {
	pb.UnimplementedSigstoreServer
}

// Signer: loads the private key and signs the digest
func sign(digest []byte) (sig []byte, pubDER []byte, err error) {
	raw, err := os.ReadFile(os.Getenv("PRIVATE_KEY"))
	if err != nil {
		return nil, nil, err
	}
	blk, _ := pem.Decode(raw)
	parsed, err := x509.ParsePKCS8PrivateKey(blk.Bytes)
	if err != nil {
		parsed, err = x509.ParseECPrivateKey(blk.Bytes)
		if err != nil {
			return nil, nil, err
		}
	}
	key := parsed.(*ecdsa.PrivateKey)

	sig, err = ecdsa.SignASN1(rand.Reader, key, digest)
	if err != nil {
		return nil, nil, err
	}
	pubDER, err = x509.MarshalPKIXPublicKey(&key.PublicKey)
	return sig, pubDER, err
}

// Entry builder: the hashedRekordRequestV002 packet ([]byte becomes base64 in JSON)
func buildEntry(digest, sig, pubDER []byte) ([]byte, error) {
	return json.Marshal(map[string]any{
		"hashedRekordRequestV002": map[string]any{
			"digest": digest,
			"signature": map[string]any{
				"content": sig,
				"verifier": map[string]any{
					"publicKey":  map[string]any{"rawBytes": pubDER},
					"keyDetails": "PKIX_ECDSA_P256_SHA_256",
				},
			},
		},
	})
}

// Client: POSTs the entry to Rekor and returns what Rekor sends back
func postToRekor(entry []byte) ([]byte, error) {
	resp, err := http.Post(os.Getenv("REKOR_URL")+"/api/v2/log/entries", "application/json", bytes.NewReader(entry))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	out, _ := io.ReadAll(resp.Body)
	if resp.StatusCode/100 != 2 {
		return nil, fmt.Errorf("rekor returned %d: %s", resp.StatusCode, out)
	}
	return out, nil
}

func (s *server) CreateEntryResponseFromHash(ctx context.Context, in *pb.CreateEntryResponseFromHashRequest) (*pb.CreateEntryResponseFromHashResponse, error) {
	sig, pubDER, err := sign(in.Sha256Digest)
	if err != nil {
		return nil, err
	}
	entry, err := buildEntry(in.Sha256Digest, sig, pubDER)
	if err != nil {
		return nil, err
	}
	rekorResp, err := postToRekor(entry)
	if err != nil {
		return nil, err
	}
	return &pb.CreateEntryResponseFromHashResponse{
		TlogEntryJson:    entry,     // what we sent
		TlogResponseJson: rekorResp, // what Rekor returned
	}, nil
}

func main() {
	_ = godotenv.Load()

	lis, err := net.Listen("tcp", "127.0.0.1:"+os.Getenv("PORT"))
	if err != nil {
		log.Fatal(err)
	}
	g := grpc.NewServer()
	pb.RegisterSigstoreServer(g, &server{})
	log.Printf("listening on 127.0.0.1:%s", os.Getenv("PORT"))
	log.Fatal(g.Serve(lis))
}