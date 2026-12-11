package mobile

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/gologme/log"
)

func TestStartYggdrasil(t *testing.T) {
	logger := log.New(os.Stdout, "", 0)
	logger.EnableLevel("error")
	logger.EnableLevel("warn")
	logger.EnableLevel("info")

	ygg := &Yggdrasil{
		logger: logger,
	}
	if err := ygg.StartAutoconfigure(); err != nil {
		t.Fatalf("Failed to start Yggdrasil: %s", err)
	}
	t.Log("Address:", ygg.GetAddressString())
	t.Log("Subnet:", ygg.GetSubnetString())
	t.Log("Routing entries:", ygg.GetRoutingEntries())
	if err := ygg.Stop(); err != nil {
		t.Fatalf("Failed to stop Yggdrasil: %s", err)
	}
}

// SendBuffer previously panicked when the caller passed a negative
// length (p[:length] out of range) and Send/SendBuffer with empty
// payload reached writePC, which also panicked.
func TestSendBufferRejectsBadLength(t *testing.T) {
	logger := log.New(os.Stdout, "", 0)
	ygg := &Yggdrasil{logger: logger}
	if err := ygg.StartAutoconfigure(); err != nil {
		t.Fatalf("Failed to start Yggdrasil: %s", err)
	}
	defer func() { _ = ygg.Stop() }()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("SendBuffer must not panic on bad length, got: %v", r)
		}
	}()
	if err := ygg.SendBuffer([]byte{1, 2, 3, 4}, -1); err != nil {
		t.Fatalf("SendBuffer returned unexpected error: %s", err)
	}
	if err := ygg.SendBuffer(nil, 0); err != nil {
		t.Fatalf("SendBuffer returned unexpected error: %s", err)
	}
	if err := ygg.Send(nil); err != nil {
		t.Fatalf("Send returned unexpected error: %s", err)
	}
}

// StartJSON previously panicked on configuration errors (for example an
// unparseable peer URI), which aborts the whole host app on Android/iOS
// instead of giving it a chance to report the problem to the user.
func TestStartJSONReturnsConfigErrors(t *testing.T) {
	tests := map[string]func(cfg map[string]any){
		"unbracketed IPv6 peer": func(cfg map[string]any) {
			cfg["Peers"] = []string{"tls://fe80::1:2:3:4:12345?maxbackoff=1m"}
		},
		"bad allowed public key": func(cfg map[string]any) {
			cfg["AllowedPublicKeys"] = []string{"not-hex"}
		},
		"bad multicast regex": func(cfg map[string]any) {
			cfg["MulticastInterfaces"] = []map[string]any{{"Regex": "(", "Beacon": true, "Listen": true}}
		},
	}
	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			cfg := map[string]any{}
			if err := json.Unmarshal(GenerateConfigJSON(), &cfg); err != nil {
				t.Fatal(err)
			}
			mutate(cfg)
			b, err := json.Marshal(cfg)
			if err != nil {
				t.Fatal(err)
			}
			ygg := &Yggdrasil{}
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("StartJSON must not panic on bad config, got: %v", r)
				}
			}()
			if err := ygg.StartJSON(b); err == nil {
				_ = ygg.Stop()
				t.Fatal("expected StartJSON to return an error")
			} else {
				t.Log(err)
			}
		})
	}
}
