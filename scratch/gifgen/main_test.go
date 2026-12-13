package main

import "testing"

func TestRedactSensitiveReplayDetails(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "SSID",
			input: "Config: added 'ssid' value 'private-network'",
			want:  "Config: added 'ssid' value '[redacted]",
		},
		{
			name:  "MAC address",
			input: "connected to aa:bb:cc:dd:ee:ff",
			want:  "connected to [MAC]",
		},
		{
			name:  "IPv4 address",
			input: "lease address=192.0.2.42",
			want:  "lease address=[IPv4]",
		},
		{
			name:  "IPv6 address",
			input: "link-local address 2001:db8::1",
			want:  "link-local address [IPv6]",
		},
		{
			name:  "supplicant ID and Wi-Fi interface",
			input: "sup-iface[0123456789abcdef,0,wlp2s0]",
			want:  "sup-iface[ID,0,wifi0]",
		},
		{
			name:  "Bluetooth mouse model",
			input: "input: Example Trackball Mouse as a USB device",
			want:  "input: [Bluetooth mouse] as a USB device",
		},
		{
			name:  "Bluetooth mouse model in device label",
			input: "Mouse [Example Trackball] on [MAC]",
			want:  "Mouse [Bluetooth device] on [MAC]",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := redact(test.input); got != test.want {
				t.Errorf("redact(%q) = %q, want %q", test.input, got, test.want)
			}

		})
	}
}
