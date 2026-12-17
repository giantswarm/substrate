// Copyright 2026 The Agent Substrate Authors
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

package workerservice

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"math/big"
	"net"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	"go.ate.dev/substrate/api/ateapi/v1"
	"go.ate.dev/substrate/cmd/ateapi/internal/ateletauth/ateletauthtest"
	"go.ate.dev/substrate/cmd/ateapi/internal/authz"
	"go.ate.dev/substrate/cmd/ateapi/internal/store"
	"go.ate.dev/substrate/cmd/ateapi/internal/store/storetest"
	"go.ate.dev/substrate/internal/ateinterceptors"
	"go.ate.dev/substrate/internal/localca"
	"go.ate.dev/substrate/internal/resources"
	"go.ate.dev/substrate/internal/substratex509"
	"go.ate.dev/substrate/internal/testcert"
)

func TestListGoneActorsRPC(t *testing.T) {
	persistence := storetest.SetupPostgresPersistence(t)
	actor := seedHostedActor(t, persistence, "")
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()

	ca, err := localca.GenerateCA("test-pod-identity", localca.KeyTypeECDSAP256, time.Hour)
	require.NoError(t, err)
	roots := x509.NewCertPool()
	roots.AddCert(ca.RootCertificate)
	serverMaterial := testcert.ServerTLSWithCA(t, ca, net.IPv4(127, 0, 0, 1), "ateapi.test")
	serverCert, err := tls.X509KeyPair(serverMaterial.Certificate, serverMaterial.PrivateKey)
	require.NoError(t, err)
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)
	spiffeID, err := url.Parse(testAteletSPIFFEID)
	require.NoError(t, err)
	clientLeaf := &x509.Certificate{
		SerialNumber: big.NewInt(2),
		NotBefore:    time.Now().Add(-time.Minute),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
		URIs:         []*url.URL{spiffeID},
	}
	require.NoError(t, substratex509.AddPodIdentityToCertificate(ateletauthtest.PodIdentityOn(testNode), clientLeaf))
	clientDER, err := x509.CreateCertificate(rand.Reader, clientLeaf, ca.RootCertificate, publicKey, ca.SigningKey)
	require.NoError(t, err)

	listener := bufconn.Listen(1 << 20)
	server := grpc.NewServer(
		grpc.Creds(credentials.NewTLS(&tls.Config{
			MinVersion:   tls.VersionTLS13,
			Certificates: []tls.Certificate{serverCert},
			ClientAuth:   tls.RequireAndVerifyClientCert,
			ClientCAs:    roots,
		})),
		grpc.ChainUnaryInterceptor(ateinterceptors.ServerUnaryInterceptor, authz.UnaryServerInterceptor(nil)),
	)
	ateapi.RegisterWorkerServiceServer(server, New(persistence, nil, testAteletSPIFFEID, nil, "", nil))
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(server.Stop)

	connection, err := grpc.NewClient("passthrough:///ateapi.test",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return listener.DialContext(ctx)
		}),
		grpc.WithTransportCredentials(credentials.NewTLS(&tls.Config{
			MinVersion:   tls.VersionTLS13,
			ServerName:   "ateapi.test",
			RootCAs:      roots,
			Certificates: []tls.Certificate{{Certificate: [][]byte{clientDER}, PrivateKey: privateKey}},
		})),
	)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, connection.Close()) })
	client := ateapi.NewWorkerServiceClient(connection)
	request := &ateapi.ListGoneActorsRequest{NodeName: testNode, ActorUids: []string{actor.GetMetadata().GetUid()}}

	response, err := client.ListGoneActors(ctx, request)
	require.NoError(t, err)
	require.Empty(t, response.GetGoneActorUids())

	_, err = persistence.DeleteActor(ctx, resources.ActorRefFromActor(actor), store.DeletePreconditions{})
	require.NoError(t, err)
	response, err = client.ListGoneActors(ctx, request)
	require.NoError(t, err)
	require.Equal(t, request.GetActorUids(), response.GetGoneActorUids())

	request.NodeName = "another-node"
	response, err = client.ListGoneActors(ctx, request)
	require.Equal(t, codes.PermissionDenied, status.Code(err))
	require.Nil(t, response)
}
