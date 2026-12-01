package resources

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ekristen/libnuke/pkg/registry"

	"github.com/qaiser42/stackit-nuke/pkg/stackit"
)

func TestComputeVolume_StringAndProperties(t *testing.T) {
	ts := time.Date(2026, 5, 7, 12, 0, 0, 0, time.UTC)
	r := &ComputeVolume{
		BaseResource:     &BaseResource{ProjectID: "proj-1", Region: "eu01"},
		ID:               "vol-abc",
		Name:             "data-1",
		AvailabilityZone: "eu01-1",
		SizeGB:           20,
		Bootable:         true,
		Status:           "AVAILABLE",
		ServerID:         "srv-xyz",
		CreatedAt:        &ts,
		Labels:           map[string]string{"env": "test"},
	}

	if got := r.String(); got != "data-1" {
		t.Errorf("String() = %q, want data-1", got)
	}

	props := r.Properties()
	rendered := props.String()
	for _, want := range []string{"vol-abc", "data-1", "proj-1", "eu01", "eu01-1", `SizeGB: "20"`, `Bootable: "true"`, "AVAILABLE", "srv-xyz"} {
		if !strings.Contains(rendered, want) {
			t.Errorf("Properties() = %q; missing %q", rendered, want)
		}
	}
}

func TestComputeVolume_RemoveWithoutAPIErrors(t *testing.T) {
	r := &ComputeVolume{
		BaseResource: &BaseResource{ProjectID: "p", Region: "r"},
		ID:           "id",
	}
	err := r.Remove(context.Background())
	if err == nil {
		t.Fatal("expected error when api is unset")
	}
	if !strings.Contains(err.Error(), "api client not set") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestComputeVolumeLister_RequiresCredentials(t *testing.T) {
	l := &ComputeVolumeLister{}
	_, err := l.List(context.Background(), &stackit.ListerOpts{ProjectID: "p", Region: "r"})
	if err == nil {
		t.Fatal("expected error when credentials missing")
	}
}

func TestComputeVolumeRegistration(t *testing.T) {
	regs := registry.GetRegistration(ComputeVolumeResource)
	if regs == nil {
		t.Fatal("ComputeVolume not registered")
	}
	if regs.Scope != stackit.ProjectScope {
		t.Errorf("scope = %q, want %q", regs.Scope, stackit.ProjectScope)
	}
	if regs.Lister == nil || regs.Resource == nil {
		t.Error("lister or resource nil in registration")
	}

	got := slices.Sorted(slices.Values(regs.DependsOn))
	want := slices.Sorted(slices.Values([]string{ComputeServerResource, ComputeSnapshotResource}))
	if !slices.Equal(got, want) {
		t.Errorf("DependsOn = %v, want %v", got, want)
	}
}
