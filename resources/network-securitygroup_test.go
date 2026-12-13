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

func TestSecurityGroup_StringAndProperties(t *testing.T) {
	ts := time.Date(2026, 5, 7, 12, 0, 0, 0, time.UTC)
	r := &SecurityGroup{
		BaseResource: &BaseResource{ProjectID: "proj-1", Region: "eu01"},
		ID:           "sg-abc",
		Name:         "web-ingress",
		Description:  "allow https",
		Stateful:     true,
		CreatedAt:    &ts,
		Labels:       map[string]string{"env": "test"},
	}

	if got := r.String(); got != "web-ingress" {
		t.Errorf("String() = %q, want web-ingress", got)
	}

	props := r.Properties()
	rendered := props.String()
	for _, want := range []string{"sg-abc", "web-ingress", "proj-1", "eu01", "allow https", `Stateful: "true"`} {
		if !strings.Contains(rendered, want) {
			t.Errorf("Properties() = %q; missing %q", rendered, want)
		}
	}
}

func TestSecurityGroup_RemoveWithoutAPIErrors(t *testing.T) {
	r := &SecurityGroup{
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

func TestSecurityGroupLister_RequiresCredentials(t *testing.T) {
	l := &SecurityGroupLister{}
	_, err := l.List(context.Background(), &stackit.ListerOpts{ProjectID: "p", Region: "r"})
	if err == nil {
		t.Fatal("expected error when credentials missing")
	}
}

func TestSecurityGroupRegistration(t *testing.T) {
	regs := registry.GetRegistration(SecurityGroupResource)
	if regs == nil {
		t.Fatal("SecurityGroup not registered")
	}
	if regs.Scope != stackit.ProjectScope {
		t.Errorf("scope = %q, want %q", regs.Scope, stackit.ProjectScope)
	}
	if regs.Lister == nil || regs.Resource == nil {
		t.Error("lister or resource nil in registration")
	}

	got := slices.Sorted(slices.Values(regs.DependsOn))
	want := []string{NetworkInterfaceResource}
	if !slices.Equal(got, want) {
		t.Errorf("DependsOn = %v, want %v", got, want)
	}
}
