package emby

import "testing"

func TestNormalizeEndpoint(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		endpoint string
		want     string
	}{
		{name: "http", endpoint: "http://localhost:8096/", want: "http://localhost:8096"},
		{name: "https path", endpoint: " https://emby.example.com/base/ ", want: "https://emby.example.com/base"},
	}

	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			got, err := NormalizeEndpoint(test.endpoint)
			if err != nil {
				t.Fatalf("NormalizeEndpoint() error = %v", err)
			}
			if got != test.want {
				t.Fatalf("NormalizeEndpoint() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestNormalizeEndpointRejectsInvalidInput(t *testing.T) {
	t.Parallel()

	tests := []string{
		"",
		"emby.example.com:8096",
		"ftp://emby.example.com",
		"https:///missing-host",
	}

	for _, endpoint := range tests {
		endpoint := endpoint
		t.Run(endpoint, func(t *testing.T) {
			t.Parallel()
			if _, err := NormalizeEndpoint(endpoint); err == nil {
				t.Fatalf("NormalizeEndpoint(%q) expected error", endpoint)
			}
		})
	}
}
