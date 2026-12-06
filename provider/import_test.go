package homelabk3s

import (
	"context"
	"fmt"
	"testing"

	"github.com/antimatter-studios/pulumi-homelab/provider/remote"
	"github.com/antimatter-studios/pulumi-homelab/provider/remote/remotetest"
	"github.com/antimatter-studios/pulumi-homelab/provider/shell"
	"github.com/blang/semver"
	p "github.com/pulumi/pulumi-go-provider"
	"github.com/pulumi/pulumi-go-provider/integration"
	"github.com/pulumi/pulumi/sdk/v3/go/common/resource"
	"github.com/pulumi/pulumi/sdk/v3/go/property"
)

const importAddress = "192.168.0.47"

func resourceURN(typ string) resource.URN {
	return resource.URN("urn:pulumi:test::test::homelab-k3s:index:" + typ + "::imported")
}

func testServer(t *testing.T, runner remote.Runner) integration.Server {
	t.Helper()
	return testServerAt(t, runner, importAddress)
}

func testServerAt(t *testing.T, runner remote.Runner, address string) integration.Server {
	t.Helper()
	server, err := integration.NewServer(t.Context(), Name, semver.MustParse("0.0.0-dev"),
		integration.WithProvider(providerWith(func(_ context.Context, cfg remote.Config) (remote.Runner, error) {
			if cfg.Address != address || cfg.Escalation != "none" || cfg.Port != 22 {
				return nil, fmt.Errorf("configuration did not reach the runner: %+v", cfg)
			}
			return runner, nil
		}, nil)))
	if err != nil {
		t.Fatal(err)
	}
	config := property.NewMap(map[string]property.Value{
		"address": property.New(address), "port": property.New(22.0), "user": property.New("test"),
		"agentSocket": property.New("/tmp/test.sock"), "hostKeys": property.New([]property.Value{property.New("test key")}),
		"readSshConfig": property.New(false), "readDefaultKeys": property.New(false),
		"readKnownHosts": property.New(false), "strictHostKeyChecking": property.New(true),
		"escalation": property.New("none"), "version": property.New("0.0.0-dev"),
	})
	checked, err := server.CheckConfig(p.CheckRequest{Inputs: config})
	if err != nil || len(checked.Failures) > 0 {
		t.Fatalf("CheckConfig: %v, %v", checked.Failures, err)
	}
	if !checked.Inputs.Get("version").Equals(config.Get("version")) {
		t.Fatal("CheckConfig dropped the engine version")
	}
	if err := server.Configure(p.ConfigureRequest{Args: checked.Inputs}); err != nil {
		t.Fatal(err)
	}
	return server
}

func fileReadCommand(path string) string {
	q := shell.Quote(path)
	return "test -f " + q + " || exit 9; stat -c '%a %U %G' " + q + " && cat " + q
}

func assertImport(t *testing.T, typ, id string, inputs property.Map, fake *remotetest.Runner, calls int) p.ReadResponse {
	t.Helper()
	server := testServer(t, fake)
	urn := resourceURN(typ)
	read, err := server.Read(p.ReadRequest{ID: id, Urn: urn})
	if err != nil || read.ID != id {
		t.Fatalf("Read(%q): ID = %q, error = %v", id, read.ID, err)
	}
	diff, err := server.Diff(p.DiffRequest{ID: id, Urn: urn, State: read.Properties, OldInputs: read.Inputs, Inputs: inputs})
	if err != nil || diff.HasChanges || len(diff.DetailedDiff) != 0 {
		t.Fatalf("Diff after ID-only Read: %+v, %v", diff, err)
	}
	if len(fake.Commands()) != calls {
		t.Fatalf("import and diff ran %v, want only %d read commands", fake.Commands(), calls)
	}
	return read
}

func TestNodeImports(t *testing.T) {
	const header = "# Managed by pulumi-homelab-k3s. Edits here are drift and will be overwritten.\n"
	for _, tc := range []struct {
		typ, role, id, config string
		args                  map[string]property.Value
	}{
		{"K3sServer", "server", "k3s", header + "cluster-init: true\n",
			map[string]property.Value{"clusterInit": property.New(true)}},
		{"K3sAgent", "agent", "k3s-agent", header + "token: \"test-token\"\nserver: \"https://pi:6443\"\n",
			map[string]property.Value{"server": property.New("https://pi:6443"), "token": property.New("test-token").WithSecret(true)}},
	} {
		t.Run(tc.typ, func(t *testing.T) {
			file := shell.Quote(unitPath(tc.id))
			command := "test -f " + file + " || exit 9; systemctl show '" + tc.id +
				"' --property=UnitFileState,ActiveState | tr '\\n' ' ' && stat -c '%a' " + file + " && cat " + file
			fake := remotetest.New().
				Once(command, remotetest.Reply{Stdout: "ActiveState=activating UnitFileState=enabled 644\n" + renderUnit(tc.role, defaultBinary, "")}).
				Once(fileReadCommand(configPath), remotetest.Reply{Stdout: "600 root root\n" + tc.config})
			read := assertImport(t, tc.typ, tc.id, property.NewMap(tc.args), fake, 2)
			config := read.Properties.Get("config")
			if config.AsString() != tc.config || !config.IsSecret() {
				t.Fatal("imported node config was not preserved as a secret")
			}
			if !read.Inputs.Get("token").IsNull() || !read.Properties.Get("written").IsNull() {
				t.Fatal("import filled declaration-only fields")
			}
		})
	}
}

func TestBinaryImport(t *testing.T) {
	const version = "v1.36.4+k3s1"
	fake := remotetest.New().Once("test -x '/usr/local/bin/k3s' || exit 9; '/usr/local/bin/k3s' --version",
		remotetest.Reply{Stdout: "k3s version " + version + " (0a1b2c3d)\n"})
	read := assertImport(t, "K3sBinary", defaultBinary, property.NewMap(map[string]property.Value{
		"version": property.New(version), "checksums": property.New(map[string]property.Value{"k3s": property.New("sha256")}),
	}), fake, 1)
	if read.Properties.Get("version").AsString() != version ||
		!read.Properties.Get("artifact").IsNull() || !read.Properties.Get("checksums").IsNull() {
		t.Fatal("import failed to preserve the observed version or invented a checksum or artifact")
	}
}

func TestNodeTokenImport(t *testing.T) {
	const path = "/mnt/storage/k3s/server/node-token"
	fake := remotetest.New().
		Once(fileReadCommand(configPath), remotetest.Reply{Stdout: "600 root root\ndata-dir: \"/mnt/storage/k3s\"\n"}).
		Once("test -f '"+path+"' || exit 9; cat '"+path+"'", remotetest.Reply{Stdout: "test-token\n"})
	read := assertImport(t, "NodeToken", importAddress+":node-token", property.NewMap(map[string]property.Value{
		"readySeconds": property.New(120.0), "dataDir": property.New("/mnt/storage/k3s"),
	}), fake, 2)
	if token := read.Properties.Get("token"); !token.IsSecret() || token.AsString() != "test-token" {
		t.Fatal("imported token was not preserved as a secret")
	}
	if !read.Properties.Get("readySeconds").IsNull() {
		t.Fatal("import filled the declaration-only timeout")
	}
}

func TestKubeconfigImport(t *testing.T) {
	const sshAddress = "127.0.0.1"
	const canonicalID = sshAddress + ":kubeconfig"
	const importID = canonicalID + ":" + importAddress
	const content = "    server: https://127.0.0.1:6443\n"
	fake := remotetest.New().On(fileReadCommand(kubeconfigPath), remotetest.Reply{Stdout: "600 root root\n" + content})
	server := testServerAt(t, fake, sshAddress)
	urn := resourceURN("Kubeconfig")

	read, err := server.Read(p.ReadRequest{ID: importID, Urn: urn})
	if err != nil || read.ID != canonicalID {
		t.Fatalf("qualified import returned ID %q, error %v", read.ID, err)
	}
	if read.Inputs.Get("server").AsString() != importAddress || read.Properties.Get("server").AsString() != importAddress {
		t.Fatal("import did not persist the API address")
	}
	if !read.Properties.Get("readySeconds").IsNull() {
		t.Fatal("import filled the declaration-only timeout")
	}
	checkConfig := func(refreshed p.ReadResponse) {
		t.Helper()
		got := refreshed.Properties.Get("config")
		if !got.IsSecret() || got.AsString() != repoint(content, importAddress) {
			t.Fatal("imported kubeconfig must carry the declared API address and remain secret")
		}
	}
	checkConfig(read)

	refresh, err := server.Read(p.ReadRequest{ID: canonicalID, Urn: urn, Inputs: read.Inputs, Properties: read.Properties})
	if err != nil || refresh.ID != canonicalID {
		t.Fatalf("refresh returned ID %q, error %v", refresh.ID, err)
	}
	checkConfig(refresh)

	inputs := read.Inputs.Set("readySeconds", property.New(120.0))
	diff, err := server.Diff(p.DiffRequest{ID: canonicalID, Urn: urn, State: refresh.Properties, Inputs: inputs})
	if err != nil || diff.HasChanges || len(diff.DetailedDiff) != 0 {
		t.Fatalf("diff after qualified import: %+v, %v", diff, err)
	}
	inputs = inputs.Set("server", property.New("another-api.example"))
	diff, err = server.Diff(p.DiffRequest{ID: canonicalID, Urn: urn, State: refresh.Properties, Inputs: inputs})
	if err != nil || !diff.HasChanges || len(diff.DetailedDiff) != 0 {
		t.Fatalf("diff after API address change: %+v, %v", diff, err)
	}
	if len(fake.Commands()) != 2 {
		t.Fatalf("import and refresh ran %v, want exactly two reads", fake.Commands())
	}
}

func TestImportedNodeAndBinaryDelete(t *testing.T) {
	for _, tc := range []struct {
		typ, id, remove string
		runner          *remotetest.Runner
	}{
		{
			"K3sServer", "k3s",
			"load=$(systemctl show -p LoadState --value 'k3s') && { [ \"$load\" = not-found ] || systemctl disable --now 'k3s'; } && pl=$(systemctl show -p LoadState --value k3s-image-prune.timer) && { [ \"$pl\" = not-found ] || systemctl disable --now k3s-image-prune.timer; } && rm -f '/etc/systemd/system/k3s.service' '/etc/rancher/k3s/config.yaml' '/etc/systemd/system/k3s-image-prune.service' '/etc/systemd/system/k3s-image-prune.timer' && systemctl daemon-reload",
			remotetest.New().
				Once("test -f '/etc/systemd/system/k3s.service' || exit 9; systemctl show 'k3s' --property=UnitFileState,ActiveState | tr '\\n' ' ' && stat -c '%a' '/etc/systemd/system/k3s.service' && cat '/etc/systemd/system/k3s.service'",
					remotetest.Reply{Stdout: "UnitFileState=enabled ActiveState=active 644\n[Service]\nExecStart=/usr/local/bin/k3s server\n"}).
				Once(fileReadCommand(configPath), remotetest.Reply{Stdout: "600 root root\nnode-name: homelab\n"}),
		},
		{
			"K3sAgent", "k3s-agent",
			"load=$(systemctl show -p LoadState --value 'k3s-agent') && { [ \"$load\" = not-found ] || systemctl disable --now 'k3s-agent'; } && pl=$(systemctl show -p LoadState --value k3s-image-prune.timer) && { [ \"$pl\" = not-found ] || systemctl disable --now k3s-image-prune.timer; } && rm -f '/etc/systemd/system/k3s-agent.service' '/etc/rancher/k3s/config.yaml' '/etc/systemd/system/k3s-image-prune.service' '/etc/systemd/system/k3s-image-prune.timer' && systemctl daemon-reload",
			remotetest.New().
				Once("test -f '/etc/systemd/system/k3s-agent.service' || exit 9; systemctl show 'k3s-agent' --property=UnitFileState,ActiveState | tr '\\n' ' ' && stat -c '%a' '/etc/systemd/system/k3s-agent.service' && cat '/etc/systemd/system/k3s-agent.service'",
					remotetest.Reply{Stdout: "UnitFileState=enabled ActiveState=active 644\n[Service]\nExecStart=/usr/local/bin/k3s agent\n"}).
				Once(fileReadCommand(configPath), remotetest.Reply{Stdout: "600 root root\nnode-name: worker\n"}),
		},
		{
			"K3sBinary", defaultBinary,
			`for unit in k3s k3s-agent; do if systemctl is-active --quiet "$unit"; then systemctl stop "$unit"; fi; done; rm -f '/usr/local/bin/k3s'`,
			remotetest.New().Once("test -x '/usr/local/bin/k3s' || exit 9; '/usr/local/bin/k3s' --version",
				remotetest.Reply{Stdout: "k3s version v1.36.4+k3s1\n"}),
		},
	} {
		t.Run(tc.typ, func(t *testing.T) {
			server := testServer(t, tc.runner)
			urn := resourceURN(tc.typ)
			read, err := server.Read(p.ReadRequest{ID: tc.id, Urn: urn})
			if err != nil || read.ID != tc.id {
				t.Fatalf("import returned ID %q, error %v", read.ID, err)
			}
			before := len(tc.runner.Commands())
			tc.runner.Once(tc.remove, remotetest.Reply{})
			if err := server.Delete(p.DeleteRequest{ID: read.ID, Urn: urn, Properties: read.Properties}); err != nil {
				t.Fatal(err)
			}
			if got := tc.runner.Commands()[before:]; len(got) != 1 || got[0] != tc.remove {
				t.Fatalf("delete ran %v, want exactly %q", got, tc.remove)
			}
		})
	}
}

func TestBinaryDiffChangesVersionAndReplacesPath(t *testing.T) {
	server := testServer(t, remotetest.New())
	old := property.NewMap(map[string]property.Value{
		"version": property.New("v1.36.4+k3s1"), "path": property.New(defaultBinary),
	})
	urn := resourceURN("K3sBinary")
	args := property.NewMap(map[string]property.Value{
		"version":   property.New("v1.36.5+k3s1"),
		"checksums": property.New(map[string]property.Value{"k3s": property.New("sha256")}),
	})
	diff, err := server.Diff(p.DiffRequest{ID: defaultBinary, Urn: urn, State: old, Inputs: args})
	if err != nil || !diff.HasChanges || len(diff.DetailedDiff) != 1 || diff.DetailedDiff["version"].Kind != p.Update {
		t.Fatalf("version diff = %+v, %v", diff, err)
	}
	args = args.Set("path", property.New("/opt/k3s"))
	diff, err = server.Diff(p.DiffRequest{ID: defaultBinary, Urn: urn, State: old, Inputs: args})
	if err != nil || !diff.HasChanges || !diff.DeleteBeforeReplace || diff.DetailedDiff["path"].Kind != p.UpdateReplace {
		t.Fatalf("path diff = %+v, %v", diff, err)
	}
}

func TestAgentCreatePreviewLeavesConfigUnknownAndSecret(t *testing.T) {
	server := testServer(t, remotetest.New())
	created, err := server.Create(p.CreateRequest{
		Urn: resourceURN("K3sAgent"), DryRun: true,
		Properties: property.NewMap(map[string]property.Value{
			"server": property.New("https://pi:6443"), "token": property.New(property.Computed).WithSecret(true),
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	if config := created.Properties.Get("config"); !config.IsSecret() || !config.IsComputed() {
		t.Fatal("preview config must be unknown and secret")
	}
}
