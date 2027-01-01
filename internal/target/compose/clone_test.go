// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package compose

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestFreezeCloneModel(t *testing.T) {
	const raw = `{
		"name":"rehearse-test",
		"services":{"app":{"image":"app:1","command":["sh","-c","echo $$VERSION"],"networks":{"default":null},
		                  "volumes":[{"type":"volume","source":"data","target":"/data"}]}},
		"networks":{"default":{"name":"rehearse-test_default","ipam":{}}},
		"volumes":{"data":{"name":"rehearse-test_data"}}
	}`
	source := []CloneVolume{{Key: "data"}}
	got, err := freezeCloneModel([]byte(raw), "rehearse-test", source)
	if err != nil {
		t.Fatal(err)
	}
	var frozen cloneModel
	if err := json.Unmarshal(got, &frozen); err != nil {
		t.Fatal(err)
	}
	network := frozen.Networks["default"]
	if !network.Internal || network.Driver != "bridge" || network.DriverOpts["com.docker.network.bridge.gateway_mode_ipv4"] != "isolated" {
		t.Errorf("network is not isolated: %+v", network)
	}
	if !strings.Contains(string(got), "$$VERSION") {
		t.Errorf("command environment reference not preserved: %s", got)
	}
	for _, tc := range []struct{ name, old, replacement, want string }{
		{"external volume", `"name":"rehearse-test_data"`, `"name":"rehearse-test_data","external":true`, "external"},
		{"shared volume", "rehearse-test_data", "source_data", "project-scoped name"},
		{"shared network", "rehearse-test_default", "source_default", "project-scoped bridge"},
		{"custom IPAM", `"ipam":{}`, `"ipam":{"config":[{"subnet":"172.20.0.0/24"}]}`, "custom network settings"},
		{"host network", `"image":"app:1"`, `"image":"app:1","network_mode":"host"`, "network_mode"},
		{"host port", `"image":"app:1"`, `"image":"app:1","ports":[8080]`, "ports"},
		{"daemon socket", `"image":"app:1"`, `"image":"app:1","use_api_socket":true`, "use_api_socket"},
		{"bind mount", `"type":"volume"`, `"type":"bind"`, "requires named volume"},
		{"unused source volume", `"source":"data"`, `"source":"other"`, "must be mounted"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := strings.Replace(raw, tc.old, tc.replacement, 1)
			if _, err := freezeCloneModel([]byte(input), "rehearse-test", source); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error = %v, want %q", err, tc.want)
			}
		})
	}
}
