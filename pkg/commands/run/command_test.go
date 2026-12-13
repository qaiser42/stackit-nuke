package run

import (
	"slices"
	"testing"
)

func TestNarrowProjectIDs(t *testing.T) {
	const errNoAllowList = "project-ids must be set in config"

	tests := []struct {
		name      string
		allowed   []string
		requested []string
		want      []string
		wantErr   string
	}{
		{
			name:    "empty allow-list",
			wantErr: errNoAllowList,
		},
		{
			name:      "empty allow-list checked before requested",
			allowed:   []string{},
			requested: []string{"proj-x"},
			wantErr:   errNoAllowList,
		},
		{
			name:    "nil requested returns allow-list",
			allowed: []string{"proj-1", "proj-2"},
			want:    []string{"proj-1", "proj-2"},
		},
		{
			name:      "empty requested returns allow-list",
			allowed:   []string{"proj-1", "proj-2"},
			requested: []string{},
			want:      []string{"proj-1", "proj-2"},
		},
		{
			name:      "valid subset",
			allowed:   []string{"proj-1", "proj-2", "proj-3"},
			requested: []string{"proj-2"},
			want:      []string{"proj-2"},
		},
		{
			name:      "requested equals allow-list",
			allowed:   []string{"proj-1", "proj-2"},
			requested: []string{"proj-1", "proj-2"},
			want:      []string{"proj-1", "proj-2"},
		},
		{
			name:      "unknown ID rejected",
			allowed:   []string{"proj-1"},
			requested: []string{"proj-x"},
			wantErr:   `project "proj-x" not in config project-ids allow-list`,
		},
		{
			name:      "mix of valid and unknown rejected",
			allowed:   []string{"proj-1", "proj-2"},
			requested: []string{"proj-1", "proj-x"},
			wantErr:   `project "proj-x" not in config project-ids allow-list`,
		},
		{
			name:      "duplicates passed through as-is",
			allowed:   []string{"proj-1", "proj-2"},
			requested: []string{"proj-1", "proj-1"},
			want:      []string{"proj-1", "proj-1"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := narrowProjectIDs(tt.allowed, tt.requested)
			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("expected error %q, got nil (result %v)", tt.wantErr, got)
				}
				if err.Error() != tt.wantErr {
					t.Errorf("error = %q, want %q", err.Error(), tt.wantErr)
				}
				if got != nil {
					t.Errorf("result = %v, want nil on error", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("result = %v, want %v", got, tt.want)
			}
		})
	}
}
