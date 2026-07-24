package ssrf_test

import (
	"context"
	"testing"

	"github.com/bdex0ted/kant/internal/domain"
	"github.com/bdex0ted/kant/internal/pkg/ssrf"
)

func TestSSRFValidator(t *testing.T) {
	validator := ssrf.NewValidator()
	ctx := context.Background()

	tests := []struct {
		name      string
		targetURL string
		expectErr bool
		errCode   domain.ErrorCode
	}{
		{
			name:      "Valid Public HTTPS URL",
			targetURL: "https://google.com",
			expectErr: false,
		},
		{
			name:      "Forbidden Scheme (file://)",
			targetURL: "file:///etc/passwd",
			expectErr: true,
			errCode:   domain.ErrCodeSSRFForbidden,
		},
		{
			name:      "Forbidden Scheme (gopher://)",
			targetURL: "gopher://127.0.0.1:70",
			expectErr: true,
			errCode:   domain.ErrCodeSSRFForbidden,
		},
		{
			name:      "Loopback IP (127.0.0.1)",
			targetURL: "http://127.0.0.1:8080",
			expectErr: true,
			errCode:   domain.ErrCodeSSRFForbidden,
		},
		{
			name:      "Localhost Domain",
			targetURL: "http://localhost:3000",
			expectErr: true,
			errCode:   domain.ErrCodeSSRFForbidden,
		},
		{
			name:      "Private IP Class A (10.0.0.1)",
			targetURL: "https://10.0.0.1/api/v1",
			expectErr: true,
			errCode:   domain.ErrCodeSSRFForbidden,
		},
		{
			name:      "Private IP Class C (192.168.1.1)",
			targetURL: "https://192.168.1.1/api",
			expectErr: true,
			errCode:   domain.ErrCodeSSRFForbidden,
		},
		{
			name:      "Cloud Metadata Endpoint (169.254.169.254)",
			targetURL: "http://169.254.169.254/latest/meta-data/",
			expectErr: true,
			errCode:   domain.ErrCodeSSRFForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := validator.ValidateURL(ctx, tt.targetURL)
			if tt.expectErr {
				if err == nil {
					t.Fatalf("expected error for URL %q, got nil", tt.targetURL)
				}
				if tt.errCode != "" && !domain.IsDomainCode(err, tt.errCode) {
					t.Errorf("expected error code %s, got %v", tt.errCode, err)
				}
			} else {
				if err != nil {
					t.Fatalf("unexpected error for URL %q: %v", tt.targetURL, err)
				}
			}
		})
	}
}
