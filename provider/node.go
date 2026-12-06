package homelabk3s

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/antimatter-studios/pulumi-homelab/provider/checks"
	"github.com/antimatter-studios/pulumi-homelab/provider/jscompat"
	"github.com/antimatter-studios/pulumi-homelab/provider/mode"
	"github.com/antimatter-studios/pulumi-homelab/provider/shell"
	"github.com/antimatter-studios/pulumi-homelab/provider/systemd"
	p "github.com/pulumi/pulumi-go-provider"
	"github.com/pulumi/pulumi-go-provider/infer"
	"golang.org/x/text/collate"
	"golang.org/x/text/language"
)

const (
	configDir     = "/etc/rancher/k3s"
	configPath    = configDir + "/config.yaml"
	configMode    = "0600"
	unitMode      = "0644"
	defaultBinary = "/usr/local/bin/k3s"
	serverService = "k3s"
	agentService  = "k3s-agent"
)

type NodeArgs struct {
	DataDir       *string        `pulumi:"dataDir,optional"`
	RequiresMount *string        `pulumi:"requiresMount,optional"`
	KubeletArg    []string       `pulumi:"kubeletArg,optional"`
	Snapshotter   *string        `pulumi:"snapshotter,optional"`
	NodeName      *string        `pulumi:"nodeName,optional"`
	NodeLabel     []string       `pulumi:"nodeLabel,optional"`
	NodeTaint     []string       `pulumi:"nodeTaint,optional"`
	Extra         map[string]any `pulumi:"extra,optional"`
	Binary        *string        `pulumi:"binary,optional"`
	Enabled       *bool          `pulumi:"enabled,optional"`
	Started       *bool          `pulumi:"started,optional"`
	// Prune runs a daily `k3s crictl rmi --prune` timer. Off by default: it deletes the images
	// no container uses, which is right only where the next pod can pull its image again.
	Prune *bool `pulumi:"prune,optional"`
}

type K3sServerArgs struct {
	NodeArgs
	Server      *string  `pulumi:"server,optional"`
	Token       *string  `pulumi:"token,optional" provider:"secret"`
	ClusterInit *bool    `pulumi:"clusterInit,optional"`
	TLSSan      []string `pulumi:"tlsSan,optional"`
	Disable     []string `pulumi:"disable,optional"`
}

type K3sAgentArgs struct {
	NodeArgs
	Server *string `pulumi:"server"`
	Token  *string `pulumi:"token" provider:"secret"`
}

type NodeState struct {
	Config     *string `pulumi:"config" provider:"secret"`
	Unit       *string `pulumi:"unit"`
	ConfigMode *string `pulumi:"configMode"`
	UnitMode   *string `pulumi:"unitMode"`
	Enabled    *bool   `pulumi:"enabled"`
	Started    *bool   `pulumi:"started"`
	Prune      *bool   `pulumi:"prune,optional"`
	Written    *bool   `pulumi:"written,optional"`
}

type configPair struct {
	key   string
	value any
}

func quoteJSON(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"', '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case '\b':
			b.WriteString(`\b`)
		case '\t':
			b.WriteString(`\t`)
		case '\n':
			b.WriteString(`\n`)
		case '\f':
			b.WriteString(`\f`)
		case '\r':
			b.WriteString(`\r`)
		default:
			if r < ' ' {
				fmt.Fprintf(&b, `\u%04x`, r)
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

func scalar(value any) (string, error) {
	switch v := value.(type) {
	case string:
		return quoteJSON(v), nil
	case *string:
		return quoteJSON(*v), nil
	case bool:
		return fmt.Sprint(v), nil
	case float64:
		return jscompat.FormatNumber(v), nil
	case int:
		return jscompat.FormatNumber(float64(v)), nil
	default:
		return "", fmt.Errorf("expected a string, number, boolean or list of strings, got %T", value)
	}
}

func renderConfig(pairs []configPair) (string, error) {
	var out strings.Builder
	out.WriteString("# Managed by pulumi-homelab-k3s. Edits here are drift and will be overwritten.\n")
	for _, pair := range pairs {
		switch v := pair.value.(type) {
		case nil:
			continue
		case []string:
			writeConfigList(&out, pair.key, v)
			continue
		case []any:
			list := make([]string, 0, len(v))
			for _, item := range v {
				s, ok := item.(string)
				if !ok {
					return "", fmt.Errorf("%s: expected a list of strings, got %T", pair.key, item)
				}
				list = append(list, s)
			}
			writeConfigList(&out, pair.key, list)
			continue
		case *string:
			if v == nil {
				continue
			}
		}
		text, err := scalar(pair.value)
		if err != nil {
			return "", fmt.Errorf("%s: %w", pair.key, err)
		}
		fmt.Fprintf(&out, "%s: %s\n", pair.key, text)
	}
	return out.String(), nil
}

func writeConfigList(out *strings.Builder, key string, list []string) {
	if len(list) > 0 {
		fmt.Fprintf(out, "%s:\n", key)
		for _, item := range list {
			fmt.Fprintf(out, "  - %s\n", quoteJSON(item))
		}
	}
}

func renderUnit(role, binary, mount string) string {
	mountLines := ""
	if mount != "" {
		mountLines = "RequiresMountsFor=" + mount + "\nConditionPathIsMountPoint=" + mount + "\n"
	}
	return fmt.Sprintf(`[Unit]
Description=Lightweight Kubernetes (k3s %s)
Documentation=https://k3s.io
Wants=network-online.target
After=network-online.target
%s
[Service]
Type=notify
EnvironmentFile=-/etc/default/%%N
ExecStartPre=-/sbin/modprobe br_netfilter
ExecStartPre=-/sbin/modprobe overlay
ExecStart=%s %s
KillMode=process
Delegate=yes
LimitNOFILE=1048576
LimitNPROC=infinity
LimitCORE=infinity
TasksMax=infinity
TimeoutStartSec=0
Restart=always
RestartSec=5s

[Install]
WantedBy=multi-user.target
`, role, mountLines, binary, role)
}

// The image prune service: `k3s crictl rmi --prune` removes the images no container uses.
//
// Not the kubelet's image GC: that is a percentage of the image filesystem, which here is the same
// array as the media, so it either never runs or churns trying to reach a share of it. This removes
// exactly the unused images and nothing a running pod has.
func renderPruneService(binary string) string {
	return fmt.Sprintf(`[Unit]
Description=Prune unused k3s container images
After=k3s.service
Requires=k3s.service

[Service]
Type=oneshot
ExecStart=%s crictl rmi --prune
`, binary)
}

// The timer that runs the prune service daily, and catches up after a missed boot.
func renderPruneTimer() string {
	return `[Unit]
Description=Prune unused k3s container images daily

[Timer]
OnCalendar=daily
Persistent=true
RandomizedDelaySec=1h

[Install]
WantedBy=timers.target
`
}

const (
	pruneServicePath = "/etc/systemd/system/k3s-image-prune.service"
	pruneTimerPath   = "/etc/systemd/system/k3s-image-prune.timer"
	pruneTimer       = "k3s-image-prune.timer"
)

func configFor(role string, args K3sServerArgs) (string, error) {
	server := args.Server
	var clusterInit any
	if valueOr(args.ClusterInit, false) {
		if role == "server" && valueOr(server, "") != "" {
			return "", errors.New("a server cannot both start a cluster and join one: set clusterInit on the first server, and server on the others")
		}
		server = nil
		if role == "server" {
			clusterInit = true
		}
	}
	if valueOr(server, "") != "" && valueOr(args.Token, "") == "" {
		return "", fmt.Errorf("this node joins %s and no token was given; set the same token on every node, or read the first server's with NodeToken", *server)
	}
	if role == "agent" && valueOr(server, "") == "" {
		return "", errors.New("an agent has to be told which server to join")
	}
	var tlsSan, disable []string
	if role == "server" {
		tlsSan, disable = args.TLSSan, args.Disable
	}
	pairs := []configPair{
		{"token", args.Token},
		{"cluster-init", clusterInit},
		{"server", server},
		{"tls-san", tlsSan},
		{"disable", disable},
		{"data-dir", args.DataDir},
		{"snapshotter", args.Snapshotter},
		{"node-name", args.NodeName},
		{"node-label", args.NodeLabel},
		{"node-taint", args.NodeTaint},
		{"kubelet-arg", args.KubeletArg},
	}
	keys := jscompat.SortedKeys(args.Extra)
	order := collate.New(language.English)
	slices.SortStableFunc(keys, order.CompareString)
	for _, key := range keys {
		pairs = append(pairs, configPair{key, args.Extra[key]})
	}
	return renderConfig(pairs)
}

func wantedNode(role string, args K3sServerArgs) (NodeState, error) {
	config, err := configFor(role, args)
	if err != nil {
		return NodeState{}, err
	}
	unit := renderUnit(role, valueOr(args.Binary, defaultBinary), valueOr(args.RequiresMount, valueOr(args.DataDir, "")))
	prune := valueOr(args.Prune, false)
	return NodeState{
		Config: &config, Unit: &unit, ConfigMode: ptr(configMode), UnitMode: ptr(unitMode), Prune: &prune,
		Enabled: ptr(valueOr(args.Enabled, true)), Started: ptr(valueOr(args.Started, true)),
		Written: ptr(true),
	}, nil
}

func unitPath(id string) string { return "/etc/systemd/system/" + id + ".service" }

func heredoc(path, content string) string {
	return "cat > " + shell.Quote(path) + " <<'PULUMI_EOF'\n" + content + "PULUMI_EOF\n"
}

func configureNodeService(id string, state NodeState) string {
	enable, start := "disable", "stop"
	if *state.Enabled {
		enable = "enable"
	}
	if *state.Started {
		start = "restart"
	}
	unit := shell.Quote(id)
	commanded := "systemctl daemon-reload && systemctl " + enable + " " + unit + " && systemctl " + start + " " + unit
	if *state.Prune {
		commanded += " && systemctl " + enable + " " + pruneTimer + " && " +
			"systemctl " + map[bool]string{true: "start", false: "stop"}[*state.Started] + " " + pruneTimer
	}
	return commanded
}

func applyNode(ctx context.Context, t *target, id string, state NodeState, requiresMount *string, binary string) error {
	if mount := valueOr(requiresMount, ""); mount != "" {
		mounted, err := t.ask(ctx, true, checks.MountedAt(mount))
		if err != nil {
			return err
		}
		if mounted.code != 0 {
			return fmt.Errorf("%s on %s is not mounted, and k3s's data directory is on it. "+
				"Refusing to write anything: with the disk absent this would create the data directory on "+
				"the root filesystem, and k3s would then start, find it empty, and build a new empty "+
				"cluster on the mount point of the real one. Mount it and deploy again.", mount, t.cfg.Address)
		}
	}
	file := unitPath(id)
	q := shell.Quote
	pruneFiles := ""
	if *state.Prune {
		pruneFiles = heredoc(pruneServicePath, renderPruneService(binary)) + "chmod 0644 " + q(pruneServicePath) + " && " +
			heredoc(pruneTimerPath, renderPruneTimer()) + "chmod 0644 " + q(pruneTimerPath) + " && "
	} else {
		// The update path: a node that had the timer before loses it here, as the files go.
		pruneFiles = "systemctl disable --now " + pruneTimer + " 2>/dev/null || true; " +
			"rm -f " + q(pruneServicePath) + " " + q(pruneTimerPath) + " && "
	}
	_, err := t.must(ctx, true, "mkdir -p "+q(configDir)+" && "+heredoc(configPath, *state.Config)+"\n"+
		"chmod "+*state.ConfigMode+" "+q(configPath)+" && "+heredoc(file, *state.Unit)+"\n"+
		"chmod "+*state.UnitMode+" "+q(file)+" && "+pruneFiles+configureNodeService(id, state))
	return err
}

func readNode(ctx context.Context, t *target, id string) (*NodeState, error) {
	q := shell.Quote
	file := q(unitPath(id))
	result, err := t.ask(ctx, true, "test -f "+file+" || exit 9; "+
		"systemctl show "+q(id)+" --property=UnitFileState,ActiveState | tr '\\n' ' ' && "+
		"stat -c '%a' "+file+" && cat "+file)
	if err != nil || result.code == 9 {
		return nil, err
	}
	if result.code != 0 {
		return nil, fmt.Errorf("could not read unit %s: %s", id, jscompat.Trim(result.stderr))
	}
	first, unit, _ := strings.Cut(result.out, "\n")
	words := jscompat.Fields(first)
	rawMode := ""
	if len(words) != 0 {
		rawMode = words[len(words)-1]
	}
	shown := systemd.ParseShow(strings.Join(words, "\n"))
	state := &NodeState{
		Unit: &unit, UnitMode: ptr(mode.NormaliseMode(rawMode)),
		Enabled: ptr(strings.HasPrefix(shown["UnitFileState"], "enabled")),
		Started: ptr(shown["ActiveState"] == "active" || shown["ActiveState"] == "activating"),
	}
	config, err := t.readFile(ctx, configPath)
	if err != nil {
		return nil, err
	}
	if config == nil {
		config = &remoteFile{}
	}
	state.Config, state.ConfigMode = &config.content, &config.mode
	return state, nil
}

type nodeInputs interface{ K3sServerArgs | K3sAgentArgs }
type nodeResource[I nodeInputs] struct{}

type K3sServer struct{ nodeResource[K3sServerArgs] }
type K3sAgent struct{ nodeResource[K3sAgentArgs] }

func (r *K3sServer) Annotate(a infer.Annotator) {
	a.SetToken("index", "K3sServer")
	a.Describe(r, "A k3s control-plane node and its systemd unit.")
}

func (r *K3sAgent) Annotate(a infer.Annotator) {
	a.SetToken("index", "K3sAgent")
	a.Describe(r, "A k3s worker and its systemd unit.")
}

func nodeArgs[I nodeInputs](inputs I) (role, id string, args K3sServerArgs) {
	switch in := any(inputs).(type) {
	case K3sServerArgs:
		return "server", serverService, in
	case K3sAgentArgs:
		return "agent", agentService, K3sServerArgs{NodeArgs: in.NodeArgs, Server: in.Server, Token: in.Token}
	default:
		panic("unexpected node input type")
	}
}

func (nodeResource[I]) WireDependencies(f infer.FieldSelector, _ *I, state *NodeState) {
	f.OutputField(&state.Config).AlwaysSecret()
}

func (nodeResource[I]) Create(ctx context.Context, req infer.CreateRequest[I]) (infer.CreateResponse[NodeState], error) {
	role, id, args := nodeArgs(req.Inputs)
	if req.DryRun {
		return infer.CreateResponse[NodeState]{ID: id, Output: NodeState{
			Config: ptr(""), Unit: ptr(""), ConfigMode: ptr(configMode), UnitMode: ptr(unitMode),
			Enabled: ptr(valueOr(args.Enabled, true)), Started: ptr(valueOr(args.Started, true)), Written: ptr(true),
		}}, nil
	}
	state, err := writeNode(ctx, id, role, args)
	return infer.CreateResponse[NodeState]{ID: id, Output: state}, err
}

func (nodeResource[I]) Read(ctx context.Context, req infer.ReadRequest[I, NodeState]) (infer.ReadResponse[I, NodeState], error) {
	t, err := targetFrom(ctx)
	if err != nil {
		return infer.ReadResponse[I, NodeState]{}, err
	}
	state, err := readNode(ctx, t, req.ID)
	if err != nil || state == nil {
		return infer.ReadResponse[I, NodeState]{}, err
	}
	state.Written = req.State.Written
	return infer.ReadResponse[I, NodeState]{ID: req.ID, Inputs: req.Inputs, State: *state}, nil
}

func writeNode(ctx context.Context, id, role string, args K3sServerArgs) (NodeState, error) {
	state, err := wantedNode(role, args)
	if err != nil {
		return NodeState{}, err
	}
	t, err := targetFrom(ctx)
	if err != nil {
		return NodeState{}, err
	}
	return state, applyNode(ctx, t, id, state, args.RequiresMount, valueOr(args.Binary, defaultBinary))
}

func (nodeResource[I]) Update(ctx context.Context, req infer.UpdateRequest[I, NodeState]) (infer.UpdateResponse[NodeState], error) {
	if req.DryRun {
		return infer.UpdateResponse[NodeState]{Output: req.State}, nil
	}
	role, _, args := nodeArgs(req.Inputs)
	state, err := writeNode(ctx, req.ID, role, args)
	return infer.UpdateResponse[NodeState]{Output: state}, err
}

func (nodeResource[I]) Diff(ctx context.Context, req infer.DiffRequest[I, NodeState]) (p.DiffResponse, error) {
	if raw, ok := infer.GetRawRequest[p.DiffRequest](ctx); ok && raw.Inputs.HasComputed() {
		return p.DiffResponse{HasChanges: true}, nil
	}
	role, _, args := nodeArgs(req.Inputs)
	want, err := wantedNode(role, args)
	if err != nil {
		return p.DiffResponse{}, err
	}
	old := req.State
	changes := differs(old.Config, want.Config) || differs(old.Unit, want.Unit) ||
		differs(old.ConfigMode, want.ConfigMode) || differs(old.UnitMode, want.UnitMode) ||
		differs(old.Enabled, want.Enabled) || differs(old.Started, want.Started) ||
		differs(old.Prune, want.Prune)
	return p.DiffResponse{HasChanges: changes}, nil
}

func (nodeResource[I]) Delete(ctx context.Context, req infer.DeleteRequest[NodeState]) (infer.DeleteResponse, error) {
	t, err := targetFrom(ctx)
	if err != nil {
		return infer.DeleteResponse{}, err
	}
	// A unit systemd does not know (LoadState not-found) is already gone; any other failure to stop
	// or disable it is an error, and then nothing is removed, so a running k3s never loses its unit.
	_, err = t.must(ctx, true, nodeDeleteCommand(req.ID))
	return infer.DeleteResponse{}, err
}

// nodeDeleteCommand stops and disables a k3s node's unit, then removes its unit file and config.
// It never names the data directory. Each step runs only if the one before it succeeded.
func nodeDeleteCommand(id string) string {
	q := shell.Quote
	return "load=$(systemctl show -p LoadState --value " + q(id) + ") && " +
		"{ [ \"$load\" = not-found ] || systemctl disable --now " + q(id) + "; } && " +
		"pl=$(systemctl show -p LoadState --value " + pruneTimer + ") && " +
		"{ [ \"$pl\" = not-found ] || systemctl disable --now " + pruneTimer + "; } && " +
		"rm -f " + q(unitPath(id)) + " " + q(configPath) + " " +
		q(pruneServicePath) + " " + q(pruneTimerPath) + " && systemctl daemon-reload"
}
