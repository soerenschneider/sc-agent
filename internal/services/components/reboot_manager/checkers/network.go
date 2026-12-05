package checkers

import (
	"bufio"
	"context"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"strings"

	"github.com/rs/zerolog/log"
	"go.uber.org/multierr"
)

const (
	NetworkCheckerName = "network"

	defaultRouteTable          = "/proc/net/route"
	defaultRequireDefaultRoute = true
	defaultPingGateway         = false

	rtfUp      = 0x0001
	rtfGateway = 0x0002
	rtfReject  = 0x0200
)

// NetworkChecker inspects the local network configuration to detect a box that failed to acquire an IPv4 address
// (e.g. via DHCP). It does not depend on remote hosts, other than optionally pinging the default gateway.
type NetworkChecker struct {
	iface               string
	requireDefaultRoute bool
	pingGateway         bool
	privileged          bool

	routeTable string
	interfaces func() ([]net.Interface, error)
	addrs      func(iface net.Interface) ([]net.Addr, error)
	ping       func(ctx context.Context, host string, privileged bool) (bool, error)
}

type NetworkOpts func(checker *NetworkChecker) error

type defaultRoute struct {
	iface   string
	gateway net.IP
	metric  int
}

func NewNetworkChecker(options ...NetworkOpts) (*NetworkChecker, error) {
	checker := &NetworkChecker{
		requireDefaultRoute: defaultRequireDefaultRoute,
		pingGateway:         defaultPingGateway,
		privileged:          getPrivilegedDefaultForPlatform(),
		routeTable:          defaultRouteTable,
		interfaces:          net.Interfaces,
		addrs: func(iface net.Interface) ([]net.Addr, error) {
			return iface.Addrs()
		},
		ping: pingHost,
	}

	var errs error
	for _, opt := range options {
		if err := opt(checker); err != nil {
			errs = multierr.Append(errs, err)
		}
	}

	if checker.pingGateway && !checker.requireDefaultRoute {
		errs = multierr.Append(errs, errors.New("'ping_gateway' requires 'require_default_route'"))
	}

	return checker, errs
}

func (c *NetworkChecker) Name() string {
	iface := c.iface
	if iface == "" {
		iface = "*"
	}
	return fmt.Sprintf("%s://%s", NetworkCheckerName, iface)
}

func (c *NetworkChecker) IsHealthy(ctx context.Context) (bool, error) {
	ifaces, err := c.relevantInterfaces()
	if err != nil {
		return false, err
	}

	hasAddr, err := c.hasGlobalIPv4Addr(ifaces)
	if err != nil {
		return false, err
	}
	if !hasAddr {
		log.Warn().Str("component", "reboot-manager").Str("checker", c.Name()).Msg("no global IPv4 address found")
		return false, nil
	}

	if !c.requireDefaultRoute {
		return true, nil
	}

	route, err := c.findDefaultRoute()
	if err != nil {
		return false, err
	}
	if route == nil {
		log.Warn().Str("component", "reboot-manager").Str("checker", c.Name()).Msg("no IPv4 default route found")
		return false, nil
	}

	if !c.pingGateway {
		return true, nil
	}

	if route.gateway == nil {
		log.Warn().Str("component", "reboot-manager").Str("checker", c.Name()).Str("iface", route.iface).Msg("default route has no gateway to ping")
		return false, nil
	}

	reachable, err := c.ping(ctx, route.gateway.String(), c.privileged)
	if err != nil {
		return false, fmt.Errorf("could not ping gateway %s: %w", route.gateway, err)
	}
	if !reachable {
		log.Warn().Str("component", "reboot-manager").Str("checker", c.Name()).Str("gateway", route.gateway.String()).Msg("gateway not reachable")
	}
	return reachable, nil
}

// relevantInterfaces returns the configured interface or, if none is configured, all interfaces except loopback.
// A configured interface that does not exist is treated as an error rather than as unhealthy, to avoid rebooting
// due to a misconfiguration.
func (c *NetworkChecker) relevantInterfaces() ([]net.Interface, error) {
	all, err := c.interfaces()
	if err != nil {
		return nil, fmt.Errorf("could not list network interfaces: %w", err)
	}

	var ret []net.Interface
	for _, iface := range all {
		if c.iface != "" && iface.Name == c.iface {
			return []net.Interface{iface}, nil
		}
		if c.iface == "" && iface.Flags&net.FlagLoopback == 0 {
			ret = append(ret, iface)
		}
	}

	if c.iface != "" {
		return nil, fmt.Errorf("interface %q not found", c.iface)
	}
	return ret, nil
}

func (c *NetworkChecker) hasGlobalIPv4Addr(ifaces []net.Interface) (bool, error) {
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 {
			continue
		}

		addrs, err := c.addrs(iface)
		if err != nil {
			return false, fmt.Errorf("could not get addresses of interface %q: %w", iface.Name, err)
		}

		for _, addr := range addrs {
			ipNet, ok := addr.(*net.IPNet)
			if !ok {
				continue
			}
			// IsGlobalUnicast excludes the 169.254.0.0/16 link-local range that's used as fallback without DHCP
			if ip := ipNet.IP.To4(); ip != nil && ip.IsGlobalUnicast() {
				return true, nil
			}
		}
	}

	return false, nil
}

// findDefaultRoute returns the usable IPv4 default route with the lowest metric, optionally restricted to the
// configured interface, or nil if there is none.
func (c *NetworkChecker) findDefaultRoute() (*defaultRoute, error) {
	file, err := os.Open(c.routeTable)
	if err != nil {
		return nil, fmt.Errorf("could not read routing table: %w", err)
	}
	defer func(file *os.File) {
		_ = file.Close()
	}(file)

	routes, err := parseDefaultRoutes(file)
	if err != nil {
		return nil, err
	}

	var best *defaultRoute
	for i := range routes {
		if c.iface != "" && routes[i].iface != c.iface {
			continue
		}
		if best == nil || routes[i].metric < best.metric {
			best = &routes[i]
		}
	}

	return best, nil
}

// parseDefaultRoutes parses the format of /proc/net/route and returns all IPv4 default routes that are up and not
// reject routes.
func parseDefaultRoutes(r io.Reader) ([]defaultRoute, error) {
	var routes []defaultRoute

	scanner := bufio.NewScanner(r)
	header := true
	for scanner.Scan() {
		if header {
			header = false
			continue
		}

		// Iface Destination Gateway Flags RefCnt Use Metric Mask MTU Window IRTT
		fields := strings.Fields(scanner.Text())
		if len(fields) < 8 {
			continue
		}

		if fields[1] != "00000000" || fields[7] != "00000000" {
			continue
		}

		flags, err := strconv.ParseUint(fields[3], 16, 32)
		if err != nil {
			return nil, fmt.Errorf("could not parse route flags %q: %w", fields[3], err)
		}
		if flags&rtfUp == 0 || flags&rtfReject != 0 {
			continue
		}

		metric, err := strconv.Atoi(fields[6])
		if err != nil {
			return nil, fmt.Errorf("could not parse route metric %q: %w", fields[6], err)
		}

		route := defaultRoute{
			iface:  fields[0],
			metric: metric,
		}

		if flags&rtfGateway != 0 {
			gateway, err := parseProcIPv4(fields[2])
			if err != nil {
				return nil, err
			}
			route.gateway = gateway
		}

		routes = append(routes, route)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("could not read routing table: %w", err)
	}

	return routes, nil
}

// parseProcIPv4 parses an IPv4 address as written in /proc/net/route, i.e. hex encoded in host byte order (which is
// little endian on all platforms we care about).
func parseProcIPv4(s string) (net.IP, error) {
	raw, err := hex.DecodeString(s)
	if err != nil || len(raw) != 4 {
		return nil, fmt.Errorf("could not parse address %q", s)
	}

	ip := make(net.IP, 4)
	binary.BigEndian.PutUint32(ip, binary.LittleEndian.Uint32(raw))
	return ip, nil
}

func pingHost(ctx context.Context, host string, privileged bool) (bool, error) {
	icmp, err := NewIcmpChecker(host)
	if err != nil {
		return false, err
	}
	icmp.privileged = privileged
	return icmp.IsHealthy(ctx)
}
