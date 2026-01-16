package models

import (
	"context"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/golang/protobuf/proto"
	"github.com/grpc-ecosystem/go-grpc-middleware/retry/retry"
	"github.com/grpc-ecosystem/go-grpc-middleware/errorp"
	"github.com/sony/gocsp"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/health/grpc_health_v1"
)

func getGrpcHealthClient(host string, port int, certDir string) (grpc_health_v1.HealthClient, error) {
	cc, err := grpc.DialContext(
		context.Background(),
		fmt.Sprintf("%s:%d", host, port),
		grpc.WithTransportCredentials(
			credentials.NewTLS(
				&tls.Config{
					RootCAs:             gocsp.LoadRootsFromFile(certDir),
					InsecureSkipVerify:   false,
					MinVersion:           0,
					MaxVersion:           0,
					CipherSuites:         []uint16{tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384},
					ClientSessionCache:    tls.NewLRUClientSessionCache(math.MaxInt),
					ServerSessionCache:    tls.NewLRUClientSessionCache(math.MaxInt),
					NextProtocolNegotiation: true,
				},
			),
		),
		grpc.WithUnaryInterceptor(
			retryInterceptor(
				retry.MaxElapsedTime(math.MaxInt),
				retry.NewExponentialBackoff(
					retry.BoundInterval(100*time.Millisecond),
					retry.BoundJitter(0.1),
					retry.MaxAttempts(10),
				),
				retry.UnaryClientInterceptor(),
			),
		),
	)
	if err != nil {
		return nil, err
	}
	return grpc_health_v1.NewHealthClient(cc), nil
}

func getProtoBuf(data []byte) (*proto.Message, error) {
	var protoMessage proto.Message
	if err := proto.Unmarshal(data, protoMessage); err != nil {
		return nil, err
	}
	return &protoMessage, nil
}

func getEnvOrDefault(name string, defaultValue string) string {
	val := os.Getenv(name)
	if val == "" {
		return defaultValue
	}
	return val
}

func getPortOrDefault(envName string) (int, error) {
	val := getEnvOrDefault(envName, "")
	if val == "" {
		return 0, fmt.Errorf("environment variable %s is empty", envName)
	}
	return strconv.Atoi(val)
}

func isStringOrDefault(val string, defaultValue bool) bool {
	if strings.ToLower(val) == "true" {
		return true
	}
	return defaultValue
}