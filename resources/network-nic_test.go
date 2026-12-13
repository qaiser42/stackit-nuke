package resources

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/ekristen/libnuke/pkg/registry"

	"github.com/qaiser42/stackit-nuke/pkg/stackit"
)

func TestNetworkInterface_StringAndProperties(t *testing.T) {
	r := &NetworkInterface{
		BaseResource: &BaseResource{ProjectID: "proj-1", Region: "eu01"},
		ID:           "nic-abc",
		Name:         "eth0-web-1",
		NetworkID:    "net-xyz",
		Device:       "srv-123",
		IPv4:         "10.0.0.5",
		MAC:          "fa:16:3e:00:00:01",
		Status:       "ACTIVE",
		Labels:       map[string]string{"env": "test"},
	}

	if got := r.String(); got != "eth0-web-1" {
		t.Errorf("String() = %q, want eth0-web-1", got)
	}

	props := r.Properties()
	rendered := props.String()
	for _, want := range []string{"nic-abc", "eth0-web-1", "proj-1", "eu01", "net-xyz", "srv-123", "10.0.0.5", "fa:16:3e:00:00:01", "ACTIVE"} {
		if !strings.Contains(rendered, want) {
			t.Errorf("Properties() = %q; missing %q", rendered, want)
		}
	}
}

func TestNetworkInterface_RemoveWithoutAPIErrors(t *testing.T) {
	r := &NetworkInterface{
		BaseResource: &BaseResource{ProjectID: "p", Region: "r"},
		ID:           "id",
		NetworkID:    "net",
	}
	err := r.Remove(context.Background())
	if err == nil {
		t.Fatal("expected error when api is unset")
	}
	if !strings.Contains(err.Error(), "api client not set") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestNetworkInterfaceLister_RequiresCredentials(t *testing.T) {
	l := &NetworkInterfaceLister{}
	_, err := l.List(context.Background(), &stackit.ListerOpts{ProjectID: "p", Region: "r"})
	if err == nil {
		t.Fatal("expected error when credentials missing")
	}
}

func TestNetworkInterfaceRegistration(t *testing.T) {
	regs := registry.GetRegistration(NetworkInterfaceResource)
	if regs == nil {
		t.Fatal("NetworkInterface not registered")
	}
	if regs.Scope != stackit.ProjectScope {
		t.Errorf("scope = %q, want %q", regs.Scope, stackit.ProjectScope)
	}
	if regs.Lister == nil || regs.Resource == nil {
		t.Error("lister or resource nil in registration")
	}

	got := slices.Sorted(slices.Values(regs.DependsOn))
	want := []string{ComputeServerResource}
	if !slices.Equal(got, want) {
		t.Errorf("DependsOn = %v, want %v", got, want)
	}
}
