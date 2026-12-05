package checkers

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const routeTableHeader = "Iface\tDestination\tGateway \tFlags\tRefCnt\tUse\tMetric\tMask\t\tMTU\tWindow\tIRTT\n"

const routeTableDhcp = routeTableHeader +
	"eth0\t00000000\t0102A8C0\t0003\t0\t0\t100\t00000000\t0\t0\t0\n" +
	"eth0\t0002A8C0\t00000000\t0001\t0\t0\t100\t00FFFFFF\t0\t0\t0\n"

const routeTableNoDefault = routeTableHeader +
	"eth0\t0002A8C0\t00000000\t0001\t0\t0\t100\t00FFFFFF\t0\t0\t0\n"

func writeRouteTable(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "route")
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func mustCIDR(t *testing.T, cidr string) net.Addr {
	t.Helper()
	ip, ipNet, err := net.ParseCIDR(cidr)
	if err != nil {
		t.Fatal(err)
	}
	ipNet.IP = ip
	return ipNet
}

func TestParseDefaultRoutes(t *testing.T) {
	tests := []struct {
		name    string
		table   string
		want    []defaultRoute
		wantErr bool
	}{
		{
			name:  "dhcp default route",
			table: routeTableDhcp,
			want:  []defaultRoute{{iface: "eth0", gateway: net.ParseIP("192.168.2.1").To4(), metric: 100}},
		},
		{
			name:  "no default route",
			table: routeTableNoDefault,
			want:  nil,
		},
		{
			name: "default route without gateway",
			table: routeTableHeader +
				"wg0\t00000000\t00000000\t0001\t0\t0\t0\t00000000\t0\t0\t0\n",
			want: []defaultRoute{{iface: "wg0", metric: 0}},
		},
		{
			name: "reject and down routes are skipped",
			table: routeTableHeader +
				"eth0\t00000000\t0102A8C0\t0203\t0\t0\t100\t00000000\t0\t0\t0\n" +
				"eth1\t00000000\t0102A8C0\t0002\t0\t0\t100\t00000000\t0\t0\t0\n",
			want: nil,
		},
		{
			name: "invalid flags",
			table: routeTableHeader +
				"eth0\t00000000\t0102A8C0\tzzzz\t0\t0\t100\t00000000\t0\t0\t0\n",
			wantErr: true,
		},
		{
			name: "invalid gateway",
			table: routeTableHeader +
				"eth0\t00000000\t0102A8\t0003\t0\t0\t100\t00000000\t0\t0\t0\n",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseDefaultRoutes(strings.NewReader(tt.table))
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseDefaultRoutes() error = %v, wantErr %v", err, tt.wantErr)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("parseDefaultRoutes() got = %v, want %v", got, tt.want)
			}
			for i := range got {
				if got[i].iface != tt.want[i].iface || got[i].metric != tt.want[i].metric || !got[i].gateway.Equal(tt.want[i].gateway) {
					t.Errorf("parseDefaultRoutes() got = %v, want %v", got[i], tt.want[i])
				}
			}
		})
	}
}

func TestNetworkChecker_findDefaultRoute(t *testing.T) {
	table := routeTableHeader +
		"wlan0\t00000000\t0101A8C0\t0003\t0\t0\t600\t00000000\t0\t0\t0\n" +
		"eth0\t00000000\t0102A8C0\t0003\t0\t0\t100\t00000000\t0\t0\t0\n"

	tests := []struct {
		name        string
		iface       string
		wantGateway string
	}{
		{name: "lowest metric wins", iface: "", wantGateway: "192.168.2.1"},
		{name: "restricted to interface", iface: "wlan0", wantGateway: "192.168.1.1"},
		{name: "no route on interface", iface: "eth1", wantGateway: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &NetworkChecker{iface: tt.iface, routeTable: writeRouteTable(t, table)}
			got, err := c.findDefaultRoute()
			if err != nil {
				t.Fatal(err)
			}
			if tt.wantGateway == "" {
				if got != nil {
					t.Errorf("findDefaultRoute() got = %v, want nil", got)
				}
				return
			}
			if got == nil || got.gateway.String() != tt.wantGateway {
				t.Errorf("findDefaultRoute() got = %v, want gateway %s", got, tt.wantGateway)
			}
		})
	}
}

func TestNetworkChecker_IsHealthy(t *testing.T) {
	up := net.FlagUp | net.FlagBroadcast
	eth0 := net.Interface{Index: 2, Name: "eth0", Flags: up}
	lo := net.Interface{Index: 1, Name: "lo", Flags: up | net.FlagLoopback}

	type fields struct {
		iface               string
		requireDefaultRoute bool
		pingGateway         bool
		routeTable          string
		interfaces          []net.Interface
		addrs               map[string][]string
		pingResult          bool
		pingErr             error
	}

	tests := []struct {
		name    string
		fields  fields
		want    bool
		wantErr bool
	}{
		{
			name: "dhcp lease and default route",
			fields: fields{
				requireDefaultRoute: true,
				routeTable:          routeTableDhcp,
				interfaces:          []net.Interface{lo, eth0},
				addrs:               map[string][]string{"lo": {"127.0.0.1/8"}, "eth0": {"192.168.2.10/24"}},
			},
			want: true,
		},
		{
			name: "only link-local fallback address",
			fields: fields{
				requireDefaultRoute: true,
				routeTable:          routeTableDhcp,
				interfaces:          []net.Interface{lo, eth0},
				addrs:               map[string][]string{"lo": {"127.0.0.1/8"}, "eth0": {"169.254.12.34/16", "fe80::1/64"}},
			},
			want: false,
		},
		{
			name: "only ipv6 address",
			fields: fields{
				requireDefaultRoute: true,
				routeTable:          routeTableDhcp,
				interfaces:          []net.Interface{eth0},
				addrs:               map[string][]string{"eth0": {"2001:db8::10/64"}},
			},
			want: false,
		},
		{
			name: "loopback address does not count",
			fields: fields{
				requireDefaultRoute: false,
				interfaces:          []net.Interface{lo, eth0},
				addrs:               map[string][]string{"lo": {"127.0.0.1/8"}},
			},
			want: false,
		},
		{
			name: "interface down",
			fields: fields{
				requireDefaultRoute: false,
				interfaces:          []net.Interface{{Index: 2, Name: "eth0"}},
				addrs:               map[string][]string{"eth0": {"192.168.2.10/24"}},
			},
			want: false,
		},
		{
			name: "address but no default route",
			fields: fields{
				requireDefaultRoute: true,
				routeTable:          routeTableNoDefault,
				interfaces:          []net.Interface{eth0},
				addrs:               map[string][]string{"eth0": {"192.168.2.10/24"}},
			},
			want: false,
		},
		{
			name: "address but no default route, route not required",
			fields: fields{
				requireDefaultRoute: false,
				routeTable:          routeTableNoDefault,
				interfaces:          []net.Interface{eth0},
				addrs:               map[string][]string{"eth0": {"192.168.2.10/24"}},
			},
			want: true,
		},
		{
			name: "address on other interface than configured",
			fields: fields{
				iface:               "eth0",
				requireDefaultRoute: false,
				interfaces:          []net.Interface{eth0, {Index: 3, Name: "eth1", Flags: up}},
				addrs:               map[string][]string{"eth1": {"10.0.0.2/24"}},
			},
			want: false,
		},
		{
			name: "configured interface missing",
			fields: fields{
				iface:      "eth1",
				interfaces: []net.Interface{lo, eth0},
			},
			wantErr: true,
		},
		{
			name: "routing table unreadable",
			fields: fields{
				requireDefaultRoute: true,
				routeTable:          "",
				interfaces:          []net.Interface{eth0},
				addrs:               map[string][]string{"eth0": {"192.168.2.10/24"}},
			},
			wantErr: true,
		},
		{
			name: "gateway reachable",
			fields: fields{
				requireDefaultRoute: true,
				pingGateway:         true,
				routeTable:          routeTableDhcp,
				interfaces:          []net.Interface{eth0},
				addrs:               map[string][]string{"eth0": {"192.168.2.10/24"}},
				pingResult:          true,
			},
			want: true,
		},
		{
			name: "gateway not reachable",
			fields: fields{
				requireDefaultRoute: true,
				pingGateway:         true,
				routeTable:          routeTableDhcp,
				interfaces:          []net.Interface{eth0},
				addrs:               map[string][]string{"eth0": {"192.168.2.10/24"}},
				pingResult:          false,
			},
			want: false,
		},
		{
			name: "ping error",
			fields: fields{
				requireDefaultRoute: true,
				pingGateway:         true,
				routeTable:          routeTableDhcp,
				interfaces:          []net.Interface{eth0},
				addrs:               map[string][]string{"eth0": {"192.168.2.10/24"}},
				pingErr:             errors.New("permission denied"),
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			routeTable := filepath.Join(t.TempDir(), "does-not-exist")
			if tt.fields.routeTable != "" {
				routeTable = writeRouteTable(t, tt.fields.routeTable)
			}

			var pinged string
			c := &NetworkChecker{
				iface:               tt.fields.iface,
				requireDefaultRoute: tt.fields.requireDefaultRoute,
				pingGateway:         tt.fields.pingGateway,
				routeTable:          routeTable,
				interfaces: func() ([]net.Interface, error) {
					return tt.fields.interfaces, nil
				},
				addrs: func(iface net.Interface) ([]net.Addr, error) {
					var ret []net.Addr
					for _, cidr := range tt.fields.addrs[iface.Name] {
						ret = append(ret, mustCIDR(t, cidr))
					}
					return ret, nil
				},
				ping: func(_ context.Context, host string, _ bool) (bool, error) {
					pinged = host
					return tt.fields.pingResult, tt.fields.pingErr
				},
			}

			got, err := c.IsHealthy(context.Background())
			if (err != nil) != tt.wantErr {
				t.Fatalf("IsHealthy() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("IsHealthy() got = %v, want %v", got, tt.want)
			}
			if tt.fields.pingGateway && pinged != "192.168.2.1" {
				t.Errorf("expected gateway 192.168.2.1 to be pinged, got %q", pinged)
			}
		})
	}
}

func TestNetworkCheckerFromMap(t *testing.T) {
	tests := []struct {
		name    string
		args    map[string]any
		wantErr bool
	}{
		{name: "nil args", args: nil},
		{name: "all args", args: map[string]any{"interface": "eth0", "require_default_route": true, "ping_gateway": true, "privileged": false}},
		{name: "empty interface", args: map[string]any{"interface": ""}, wantErr: true},
		{name: "ping without route", args: map[string]any{"require_default_route": false, "ping_gateway": true}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NetworkCheckerFromMap(tt.args)
			if (err != nil) != tt.wantErr {
				t.Errorf("NetworkCheckerFromMap() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
