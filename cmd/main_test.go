package main

import (
	"strings"
	"testing"

	"k8s.io/apimachinery/pkg/types"
)

func TestParseNamespacedName(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    types.NamespacedName
		wantErr bool
	}{
		{"valid", "preview-system/forgejo-git-token", types.NamespacedName{Namespace: "preview-system", Name: "forgejo-git-token"}, false},
		{"empty name", "ns/", types.NamespacedName{}, true},
		{"empty namespace", "/x", types.NamespacedName{}, true},
		{"extra slash", "a/b/c", types.NamespacedName{}, true},
		{"no slash", "plain", types.NamespacedName{}, true},
		{"empty", "", types.NamespacedName{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseNamespacedName("--forge-token-secret", tt.value)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected an error, got %v", got)
				}
				for _, part := range []string{"--forge-token-secret", tt.value, "preview-system/forgejo-git-token"} {
					if !strings.Contains(err.Error(), part) {
						t.Errorf("error %q missing %q", err, part)
					}
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestOptionalSecretRef(t *testing.T) {
	if ref, err := optionalSecretRef("--f", ""); err != nil || ref.Name != "" {
		t.Fatalf("empty value: got %v, %v; want zero reference, nil", ref, err)
	}
	ref, err := optionalSecretRef("--f", "ns/name")
	if err != nil || ref.Namespace != "ns" || ref.Name != "name" {
		t.Fatalf("valid value: got %v, %v", ref, err)
	}
	if _, err := optionalSecretRef("--f", "bad"); err == nil ||
		!strings.Contains(err.Error(), "--f") || !strings.Contains(err.Error(), `"bad"`) {
		t.Fatalf("malformed value: got %v, want an error naming the flag and value", err)
	}
}
