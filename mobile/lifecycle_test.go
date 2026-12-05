package mobile

import (
	"bytes"
	"fmt"
	"net"
	"testing"
	"time"

	"github.com/pion/dtls/v3"
	"github.com/samosvalishe/free-turn-proxy/internal/clientsdb"
	"github.com/samosvalishe/free-turn-proxy/internal/transport/dtlsdial"
)

func TestDirectMobileLifecycle(t *testing.T) {
	SetStateDir(t.TempDir())
	defer SetStateDir("")
	for cycle := range 50 {
		t.Run(fmt.Sprintf("cycle-%02d", cycle), func(t *testing.T) {
			reconnects := 0
			if cycle == 0 {
				reconnects = 20
			}
			exerciseMobileSession(t, reconnects)
		})
	}
}

func exerciseMobileSession(t *testing.T, reconnects int) {
	t.Helper()
	loopback := net.IPv4(127, 0, 0, 1)
	listener, accepted, fingerprint := startMobileEcho(t, loopback)
	bind, err := net.ListenUDP("udp4", &net.UDPAddr{IP: loopback})
	if err != nil {
		t.Fatal(err)
	}
	address := bind.LocalAddr()
	if closeErr := bind.Close(); closeErr != nil {
		t.Fatal(closeErr)
	}
	local, ok := address.(*net.UDPAddr)
	if !ok {
		t.Fatalf("unexpected mobile listener address: %v", address)
	}
	defer Stop()
	configJSON := fmt.Sprintf(`{"peer":%q,"clientId":"0123456789abcdef0123456789abcdef","provider":"direct","proxy":{"listen":%q},"turn":{"n":1},"dtlsFingerprint":%q}`,
		listener.Addr().String(), local.String(), fingerprint,
	)
	client, err := net.DialUDP("udp4", nil, local)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = client.Close() }()

	messageID := 0
	checkTraffic := func() {
		t.Helper()
		select {
		case <-accepted:
		case <-time.After(10 * time.Second):
			t.Fatalf("no DTLS session was accepted: %+v", GetState())
		}
		messageID++
		payload := fmt.Appendf(nil, "mobile fixture %d", messageID)
		buffer := make([]byte, 64)
		until := time.Now().Add(2 * time.Second)
		for time.Now().Before(until) {
			_ = client.SetDeadline(time.Now().Add(100 * time.Millisecond))
			if _, err := client.Write(payload); err != nil {
				continue
			}
			n, err := client.Read(buffer)
			if err == nil && bytes.Equal(payload, buffer[:n]) {
				return
			}
		}
		t.Fatal("mobile relay did not return the payload")
	}

	if err := Start(configJSON); err != nil {
		t.Fatal(err)
	}
	checkTraffic()
	for range reconnects {
		Reconnect()
		checkTraffic()
	}
	Stop()
	Stop()
	if state := GetState(); state.State != StateIdle {
		t.Fatalf("after Stop: %+v", state)
	}
}

func startMobileEcho(t *testing.T, loopback net.IP) (net.Listener, <-chan struct{}, string) {
	t.Helper()
	cert, err := dtlsdial.GenerateSelfSignedCert()
	if err != nil {
		t.Fatal(err)
	}
	listener, err := dtls.ListenWithOptions("udp", &net.UDPAddr{IP: loopback},
		dtls.WithCertificates(cert),
		dtls.WithExtendedMasterSecret(dtls.RequireExtendedMasterSecret),
		dtls.WithCipherSuites(dtls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256),
		dtls.WithConnectionIDGenerator(dtls.RandomCIDGenerator(8)),
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })

	accepted := make(chan struct{}, 24)
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go func() {
				defer func() { _ = conn.Close() }()
				if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
					return
				}
				_, data, err := clientsdb.AcceptClientID(conn, func(string, byte) error { return nil })
				if err != nil {
					return
				}
				accepted <- struct{}{}
				packet := make([]byte, 1024)
				for {
					n, err := data.Read(packet)
					if err != nil {
						return
					}
					if _, err := data.Write(packet[:n]); err != nil {
						return
					}
				}
			}()
		}
	}()
	return listener, accepted, dtlsdial.CertificateFingerprint(cert)
}
