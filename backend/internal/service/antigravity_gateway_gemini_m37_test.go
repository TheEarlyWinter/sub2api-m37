package service

import "testing"

func TestExtractGeminiThinkingLevel(t *testing.T) {
	tests := []struct {
		name string
		body string
		want string
		nil  bool
	}{
		{
			name: "nested generation config",
			body: `{"generationConfig":{"thinkingConfig":{"thinkingLevel":"HIGH"}}}`,
			want: "high",
		},
		{
			name: "top-level thinking config",
			body: `{"thinkingConfig":{"thinkingLevel":" MEDIUM "}}`,
			want: "medium",
		},
		{
			name: "nested config takes precedence",
			body: `{"thinkingConfig":{"thinkingLevel":"LOW"},"generationConfig":{"thinkingConfig":{"thinkingLevel":"HIGH"}}}`,
			want: "high",
		},
		{
			name: "missing level",
			body: `{"generationConfig":{"temperature":0.2}}`,
			nil:  true,
		},
		{
			name: "invalid json",
			body: `{`,
			nil:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := extractGeminiThinkingLevel([]byte(tt.body))
			if tt.nil {
				if got != nil {
					t.Fatalf("extractGeminiThinkingLevel() = %q, want nil", *got)
				}
				return
			}
			if got == nil {
				t.Fatalf("extractGeminiThinkingLevel() = nil, want %q", tt.want)
			}
			if *got != tt.want {
				t.Fatalf("extractGeminiThinkingLevel() = %q, want %q", *got, tt.want)
			}
		})
	}
}
