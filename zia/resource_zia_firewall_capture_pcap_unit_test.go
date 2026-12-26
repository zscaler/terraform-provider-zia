package zia

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

type capturePCAPSpec struct {
	orderedRuleSpec
	create, read crudFunc
}

func capturePCAPSpecs() []capturePCAPSpec {
	var specs []capturePCAPSpec
	for _, s := range orderedRuleSpecs() {
		switch s.name {
		case "firewall_dns_rules":
			specs = append(specs, capturePCAPSpec{s, resourceFirewallDNSRulesCreate, resourceFirewallDNSRulesRead})
		case "firewall_ips_rules":
			specs = append(specs, capturePCAPSpec{s, resourceFirewallIPSRulesCreate, resourceFirewallIPSRulesRead})
		}
	}
	return specs
}

func (s capturePCAPSpec) plan(f *unitFixture, d *schema.ResourceData, config map[string]any) *terraform.InstanceDiff {
	f.t.Helper()
	diff, err := s.resource().Diff(context.Background(), d.State(), terraform.NewResourceConfigRaw(config), f.client)
	if err != nil {
		f.t.Fatalf("plan failed: %v", err)
	}
	return diff
}

// A rule created with capture_pcap = true has packet capture enabled in ZIA,
// and the next plan is empty.
func TestCapturePCAP_CreateEnablesPacketCapture(t *testing.T) {
	for _, s := range capturePCAPSpecs() {
		s := s
		t.Run(s.name, func(t *testing.T) {
			f := newUnitFixture(t)
			fake := newFakeRuleList(f, 0, s.listPath, s.itemPath, s.parentPath, s.fields)

			config := map[string]any{"name": "Capture", "order": 1, "rank": 7, "capture_pcap": true}
			d := f.resourceData(s.resource(), "", config)
			if e := f.run(s.create, d); e != "" {
				t.Fatalf("unexpected error: %s", e)
			}
			if len(fake.list) != 1 {
				t.Fatalf("%d rules after create, want 1", len(fake.list))
			}
			if got := fake.list[0]["capturePCAP"]; got != true {
				t.Errorf("created with capturePCAP %v, want true", got)
			}
			if diff := s.plan(f, d, config); diff != nil && !diff.Empty() {
				t.Errorf("follow-up plan has drift: %+v", diff.Attributes)
			}
		})
	}
}

// Changing capture_pcap in the configuration changes it in ZIA.
func TestCapturePCAP_UpdateChangesPacketCapture(t *testing.T) {
	for _, s := range capturePCAPSpecs() {
		for _, want := range []bool{true, false} {
			s, want := s, want
			name := s.name + "/disable"
			if want {
				name = s.name + "/enable"
			}
			t.Run(name, func(t *testing.T) {
				f := newUnitFixture(t)
				fake := newFakeRuleList(f, 1, s.listPath, s.itemPath, s.parentPath, map[string]any{"capturePCAP": !want})

				state := map[string]any{"rule_id": 1001, "name": ruleName(1), "order": 1, "rank": 7, "capture_pcap": !want}
				config := map[string]any{"name": ruleName(1), "order": 1, "rank": 7, "capture_pcap": want}
				d := f.updateData(s.resource(), "1001", state, config)
				if e := f.run(s.update, d); e != "" {
					t.Fatalf("unexpected error: %s", e)
				}
				if got := fake.list[0]["capturePCAP"]; got != want {
					t.Errorf("capturePCAP %v after the update, want %v", got, want)
				}
			})
		}
	}
}

// When packet capture was enabled outside Terraform and the configuration does
// not set capture_pcap, updating another attribute leaves it enabled.
func TestCapturePCAP_UpdateOfAnotherAttributeKeepsPacketCapture(t *testing.T) {
	for _, s := range capturePCAPSpecs() {
		s := s
		t.Run(s.name, func(t *testing.T) {
			f := newUnitFixture(t)
			fake := newFakeRuleList(f, 1, s.listPath, s.itemPath, s.parentPath, map[string]any{"capturePCAP": true})

			d := f.resourceData(s.resource(), "1001", map[string]any{"rule_id": 1001, "name": ruleName(1), "order": 1, "rank": 7})
			if e := f.run(s.read, d); e != "" {
				t.Fatalf("read: %s", e)
			}
			if got := d.Get("capture_pcap").(bool); !got {
				t.Error("capture_pcap is false after a read, want true")
			}

			planned := s.plan(f, d, map[string]any{"name": "Renamed", "order": 1, "rank": 7})
			update, err := schema.InternalMap(s.resource().Schema).Data(d.State(), planned)
			if err != nil {
				t.Fatal(err)
			}
			if e := f.run(s.update, update); e != "" {
				t.Fatalf("update: %s", e)
			}
			if got := fake.list[0]; got["name"] != "Renamed" || got["capturePCAP"] != true {
				t.Errorf("rule after the update: name %v, capturePCAP %v, want \"Renamed\" and true", got["name"], got["capturePCAP"])
			}
		})
	}
}
