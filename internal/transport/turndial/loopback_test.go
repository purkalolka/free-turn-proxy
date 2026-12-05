package turndial

import (
	"bytes"
	"context"
	"net"
	"testing"
	"time"

	"github.com/pion/turn/v5"
)

func TestLoopbackTURNAllocation(t *testing.T) {
	for _, network := range []string{"udp", "tcp"} {
		t.Run(network, func(t *testing.T) {
			address, server := startLoopbackTURN(t, network)
			peer, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = peer.Close() })
			peerAddr := peer.LocalAddr().(*net.UDPAddr)
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			stream, err := Open(ctx, Config{TransportUDP: network == "udp"}, peerAddr, "fixture", "fixture-password", address)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = stream.Close() })

			deadline, _ := ctx.Deadline()
			if err := peer.SetDeadline(deadline); err != nil {
				t.Fatal(err)
			}
			if err := stream.Relay.SetDeadline(deadline); err != nil {
				t.Fatal(err)
			}
			payload := []byte("controlled TURN payload")
			if _, err := stream.Relay.WriteTo(payload, peerAddr); err != nil {
				t.Fatal(err)
			}
			buffer := make([]byte, 1024)
			n, relay, err := peer.ReadFromUDP(buffer)
			if err != nil || !bytes.Equal(buffer[:n], payload) {
				t.Fatalf("outbound relay payload mismatch: %v", err)
			}
			if _, err := peer.WriteToUDP(buffer[:n], relay); err != nil {
				t.Fatal(err)
			}
			n, source, err := stream.Relay.ReadFrom(buffer)
			if err != nil || source.String() != peerAddr.String() || !bytes.Equal(buffer[:n], payload) {
				t.Fatalf("inbound relay payload mismatch: %v", err)
			}
			if err := stream.Close(); err != nil {
				t.Fatal(err)
			}
			// The UDP deallocation transaction is written without waiting for a response.
			until := time.Now().Add(time.Second)
			for server.AllocationCount() != 0 && time.Now().Before(until) {
				time.Sleep(time.Millisecond)
			}
			if allocations := server.AllocationCount(); allocations != 0 {
				t.Errorf("TURN server retained %d allocations after Close", allocations)
			}
		})
	}
}

func startLoopbackTURN(t *testing.T, network string) (string, *turn.Server) {
	t.Helper()
	const realm = "freeturn.test"
	key := turn.GenerateAuthKey("fixture", realm, "fixture-password")
	config := turn.ServerConfig{
		Realm: realm,
		AuthHandler: func(attrs *turn.RequestAttributes) (string, []byte, bool) {
			return "fixture", key, attrs.Username == "fixture"
		},
	}
	relay := &turn.RelayAddressGeneratorStatic{RelayAddress: net.IPv4(127, 0, 0, 1), Address: "127.0.0.1"}
	var address string
	if network == "udp" {
		conn, err := net.ListenPacket("udp4", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = conn.Close() })
		address = conn.LocalAddr().String()
		config.PacketConnConfigs = []turn.PacketConnConfig{{PacketConn: conn, RelayAddressGenerator: relay}}
	} else {
		listener, err := net.Listen("tcp4", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = listener.Close() })
		address = listener.Addr().String()
		config.ListenerConfigs = []turn.ListenerConfig{{Listener: listener, RelayAddressGenerator: relay}}
	}
	server, err := turn.NewServer(config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = server.Close() })
	return address, server
}
